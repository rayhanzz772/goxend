package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"gobridge/internal/config"
	"gobridge/internal/discovery"
	"gobridge/internal/handler"
	"gobridge/internal/middleware"
	"gobridge/internal/repository"
	"gobridge/internal/server"
	"gobridge/internal/service"
	"gobridge/internal/storage"
	"gobridge/internal/transport/websocket"
	"gobridge/web"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	staticFS, err := fs.Sub(web.FS, "dist")
	if err != nil {
		return fmt.Errorf("static files: %w", err)
	}

	repo := repository.New()
	pairingSvc := service.NewPairing(repo, cfg.SessionTTL)
	deviceSvc := service.NewDevice(repo)
	hub := websocket.NewHub(logger)

	store, err := storage.NewFS(cfg.StoragePath)
	if err != nil {
		return fmt.Errorf("storage: %w", err)
	}
	if err := store.CleanupAll(); err != nil {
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

	deps := server.Deps{
		Health:    handler.NewHealth(cfg.AppName, cfg.AppVersion),
		Pairing:   handler.NewPairing(pairingSvc, advertiseProvider(cfg)),
		Devices:   handler.NewDevice(deviceSvc, hub),
		Events:    handler.NewEvents(deviceSvc, hub),
		Auth:      middleware.AuthRequired(deviceSvc),
		Transfers: handler.NewTransfer(transferSvc),
		Actor:     middleware.Actor(deviceSvc),
	}
	httpServer := server.New(cfg, logger, deps, staticFS)

	if cfg.MDNS {
		adv := discovery.NewZeroconf(cfg.AppName, cfg.Port, cfg.AppVersion, logger)
		if err := adv.Start(ctx); err != nil {
			logger.Warn("mdns unavailable, continuing without discovery", "error", err)
		} else {
			defer adv.Close()
		}
	}

	watcher := discovery.NewWatcher(5*time.Second, func(ips []string) {
		urls := advertiseURLs(cfg, ips)
		logger.Info("network changed", "advertise_urls", urls)
		hub.BroadcastHost(websocket.Event{
			Type: "host.network_changed",
			Data: map[string]any{"primary_url": urls[0], "urls": urls},
		})
	})
	go watcher.Start(ctx)

	errCh := make(chan error, 1)
	go func() { errCh <- httpServer.ListenAndServe() }()

	logger.Info("server starting", "name", cfg.AppName, "version", cfg.AppVersion, "addr", cfg.Addr(), "advertise_url", advertiseBaseURL(cfg))

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// advertiseBaseURL is the base URL embedded in pairing QR codes.
// Uses GOBRIDGE_ADVERTISE_HOST if set, else the first non-loopback IPv4.
func advertiseBaseURL(cfg config.Config) string {
	host := cfg.AdvertiseHost
	if strings.Contains(host, "://") {
		return strings.TrimSuffix(host, "/")
	}
	if host == "" {
		host = discovery.Primary(discovery.Candidates())
	}
	return fmt.Sprintf("http://%s", net.JoinHostPort(host, fmt.Sprint(cfg.Port)))
}

func advertiseURLs(cfg config.Config, ips []string) []string {
	if cfg.AdvertiseHost != "" {
		return []string{advertiseBaseURL(cfg)}
	}
	out := make([]string, 0, len(ips))
	for _, ip := range ips {
		out = append(out, fmt.Sprintf("http://%s", net.JoinHostPort(ip, fmt.Sprint(cfg.Port))))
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
