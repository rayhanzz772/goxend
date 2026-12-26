package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"goxend/internal/cert"
	"goxend/internal/config"
	"goxend/internal/discovery"
	"goxend/internal/handler"
	"goxend/internal/middleware"
	"goxend/internal/platform/windows"
	"goxend/internal/repository"
	"goxend/internal/server"
	"goxend/internal/service"
	"goxend/internal/storage"
	"goxend/internal/transport/websocket"
	"goxend/web"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(logWriter(), nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	staticFS, err := fs.Sub(web.FS, "dist")
	if err != nil {
		return fmt.Errorf("static files: %w", err)
	}

	repo := repository.New()
	recovered, err := repo.LoadFile(cfg.StatePath, time.Now())
	if err != nil {
		logger.Warn("state load failed, starting clean", "path", cfg.StatePath, "error", err)
	} else if recovered {
		logger.Warn("corrupt state file quarantined, starting clean", "path", cfg.StatePath)
	}
	repo.SetPersister(repository.FilePersister(cfg.StatePath), func(err error) {
		logger.Warn("state persist failed (will retry on next change)", "error", err)
	})
	if err := repo.Flush(); err != nil {
		logger.Warn("state persist failed", "error", err)
	}
	pairingSvc := service.NewPairing(repo, cfg.SessionTTL)
	deviceSvc := service.NewDevice(repo)
	hub := websocket.NewHub(logger)

	store, err := storage.NewFS(cfg.StoragePath)
	if err != nil {
		return fmt.Errorf("storage: %w", err)
	}
	if err := store.CleanupTemps(); err != nil {
		return fmt.Errorf("storage cleanup: %w", err)
	}
	keep := map[string]bool{}
	for _, t := range repo.ListTransfers() {
		if t.Status == "completed" {
			keep[t.ID] = true
		}
	}
	if err := store.CleanupOrphans(keep); err != nil {
		return fmt.Errorf("storage cleanup: %w", err)
	}
	transferSvc := service.NewTransferService(repo, store, cfg.MaxFileSize, cfg.MaxConcurrentFiles, func(ev service.Event) {
		hub.SendToParticipants(ev.Transfer.SenderID, ev.Transfer.RecipientID, websocket.Event{
			Type: ev.Type,
			Data: map[string]any{
				"transfer":          ev.Transfer,
				"bytes_transferred": ev.BytesTransferred,
				"total_bytes":       ev.TotalBytes,
				"percentage":        ev.Percentage,
				"status":            string(ev.Transfer.Status),
			},
		})
	})

	// TLS 1.3 (AES-256-GCM) with a self-signed certificate stored beside state.json.
	var certMgr *cert.Manager
	if cfg.TLS {
		mgr, err := cert.LoadOrCreate(filepath.Dir(cfg.StatePath), discovery.Candidates())
		if err != nil {
			return fmt.Errorf("tls certificate: %w", err)
		}
		certMgr = mgr
		if err := windows.InstallTrustedCert(mgr.CertPEM()); err != nil {
			logger.Warn("could not install trusted certificate", "error", err)
		}
		logger.Info("tls ready", "fingerprint", mgr.Fingerprint())
	}

	hostAuth := service.NewHostAuth(repo, cfg.SessionTTL)
	if cfg.HostPIN != "" && !hostAuth.PINSet() {
		if _, err := hostAuth.Setup(cfg.HostPIN); err != nil {
			logger.Warn("could not preset host PIN from GOXEND_HOST_PIN", "error", err)
		}
	}

	deps := server.Deps{
		Health:    handler.NewHealth(cfg.AppName, cfg.AppVersion),
		Pairing:   pairingHandler(cfg, pairingSvc, certMgr),
		Devices:   handler.NewDevice(deviceSvc, hub),
		Events:    handler.NewEvents(deviceSvc, hub).WithHostAuth(hostAuth),
		Host:      handler.NewHost(hostAuth),
		Auth:      middleware.AuthRequired(deviceSvc),
		HostAuth:  middleware.HostRequired(hostAuth),
		Transfers: handler.NewTransfer(transferSvc),
		Actor:     middleware.Actor(deviceSvc, hostAuth),
	}
	httpServer := server.New(cfg, logger, deps, staticFS)
	if certMgr != nil {
		httpServer.TLSConfig = certMgr.TLSConfig()
		// HTTP/2 in Go requires an AES-128 cipher suite, which would break the
		// AES-256 pin; the UI and WebSocket run fine over HTTP/1.1.
		httpServer.TLSNextProto = map[string]func(*http.Server, *tls.Conn, http.Handler){}
	}

	if cfg.MDNS {
		adv := discovery.NewZeroconf(cfg.AppName, cfg.Port, cfg.AppVersion, logger)
		if err := adv.Start(ctx); err != nil {
			logger.Warn("mdns unavailable, continuing without discovery", "error", err)
		} else {
			defer adv.Close()
		}
	}

	watcher := discovery.NewWatcher(5*time.Second, func(ips []string) {
		if certMgr != nil {
			if err := certMgr.EnsureForIPs(ips); err != nil {
				logger.Warn("certificate rotation failed", "error", err)
			} else {
				logger.Info("tls certificate ready", "fingerprint", certMgr.Fingerprint())
			}
		}
		urls := advertiseURLs(cfg, ips)
		logger.Info("network changed", "advertise_urls", urls)
		hub.BroadcastHost(websocket.Event{
			Type: "host.network_changed",
			Data: map[string]any{"primary_url": urls[0], "urls": urls},
		})
	})
	go watcher.Start(ctx)

	errCh := make(chan error, 1)
	go func() {
		if certMgr != nil {
			errCh <- httpServer.ListenAndServeTLS("", "")
		} else {
			errCh <- httpServer.ListenAndServe()
		}
	}()

	logger.Info("server starting", "name", cfg.AppName, "version", cfg.AppVersion, "addr", cfg.Addr(), "advertise_url", advertiseBaseURL(cfg))

	// Windows release build: show the UI in a native WebView2 window instead
	// of sending the user to a browser. The backend runs in-process.
	if cfg.Window {
		if err := waitReady(ctx, cfg.Port, errCh); err != nil {
			return serverErr(cfg, err)
		}
		localURL := fmt.Sprintf("%s://127.0.0.1:%d", scheme(cfg), cfg.Port)
		switch err := windows.OpenDesktop(localURL); {
		case err == nil:
			// Window closed: shut the server down and exit.
		case errors.Is(err, windows.ErrDesktopUnsupported):
			logger.Warn("desktop window unsupported, serving headless", "url", localURL)
			goto headless
		default:
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = httpServer.Shutdown(shutdownCtx)
			return fmt.Errorf("desktop window: %w", err)
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}

headless:
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return serverErr(cfg, err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// logWriter mirrors logs to %LOCALAPPDATA%\GoXend\goxend.log on Windows,
// where the release binary runs without a console.
func logWriter() io.Writer {
	path := windows.DefaultLogPath()
	if path == "" {
		return os.Stdout
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return os.Stdout
	}
	if info, err := os.Stat(path); err == nil && info.Size() > 2<<20 {
		_ = os.Remove(path + ".old")
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return os.Stdout
	}
	return io.MultiWriter(f, os.Stdout)
}

// serverErr wraps ListenAndServe errors, calling out the single-instance case.
func serverErr(cfg config.Config, err error) error {
	if strings.Contains(err.Error(), "address already in use") {
		return fmt.Errorf("GoXend is already running or port %d is in use: %w", cfg.Port, err)
	}
	return fmt.Errorf("http server: %w", err)
}

// waitReady polls the loopback port until the HTTP server accepts connections
// or fails, so the desktop window never navigates to a dead page.
func waitReady(ctx context.Context, port int, errCh <-chan error) error {
	addr := net.JoinHostPort("127.0.0.1", fmt.Sprint(port))
	deadline := time.Now().Add(5 * time.Second)
	for {
		select {
		case err := <-errCh:
			return err
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("server did not become ready on %s", addr)
		}
		select {
		case err := <-errCh:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func scheme(cfg config.Config) string {
	if cfg.TLS {
		return "https"
	}
	return "http"
}

func pairingHandler(cfg config.Config, pairingSvc *service.PairingService, certMgr *cert.Manager) *handler.Pairing {
	h := handler.NewPairing(pairingSvc, advertiseProvider(cfg))
	if certMgr != nil {
		h.WithCertificate(certMgr.Fingerprint, certMgr.CertPEM)
	}
	return h
}

// advertiseBaseURL is the base URL embedded in pairing QR codes.
// Uses GOXEND_ADVERTISE_HOST if set, else the first non-loopback IPv4.
func advertiseBaseURL(cfg config.Config) string {
	host := cfg.AdvertiseHost
	if strings.Contains(host, "://") {
		return strings.TrimSuffix(host, "/")
	}
	if host == "" {
		host = discovery.Primary(discovery.Candidates())
	}
	return fmt.Sprintf("%s://%s", scheme(cfg), net.JoinHostPort(host, fmt.Sprint(cfg.Port)))
}

func advertiseURLs(cfg config.Config, ips []string) []string {
	if cfg.AdvertiseHost != "" {
		return []string{advertiseBaseURL(cfg)}
	}
	out := make([]string, 0, len(ips))
	for _, ip := range ips {
		out = append(out, fmt.Sprintf("%s://%s", scheme(cfg), net.JoinHostPort(ip, fmt.Sprint(cfg.Port))))
	}
	if len(out) == 0 {
		out = append(out, advertiseBaseURL(cfg))
	}
	return out
}

// advertiseProvider reads current network state on every pairing request.
func advertiseProvider(cfg config.Config) handler.AdvertiseProvider {
	return func() (string, []string) {
		urls := advertiseURLs(cfg, discovery.Candidates())
		return urls[0], urls
	}
}
