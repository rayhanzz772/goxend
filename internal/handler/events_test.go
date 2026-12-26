package handler_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	gorilla "github.com/gorilla/websocket"

	"goxend/internal/handler"
	"goxend/internal/middleware"
	"goxend/internal/repository"
	"goxend/internal/service"
	"goxend/internal/transport/websocket"
)

func TestBroadcastHostReachesOnlyHostClients(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := repository.New()
	pairingSvc := service.NewPairing(repo, time.Hour)
	deviceSvc := service.NewDevice(repo)
	hostAuth := service.NewHostAuth(repo, time.Hour)
	hostToken, err := hostAuth.Setup("1234")
	if err != nil {
		t.Fatal(err)
	}
	hub := websocket.NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))

	token, _, _ := pairingSvc.CreatePairing(context.Background())
	_, session, err := pairingSvc.Join(context.Background(), service.JoinInput{Token: token, Name: "Pixel", Platform: "android"})
	if err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	r.GET("/api/v1/events", handler.NewEvents(deviceSvc, hub).WithHostAuth(hostAuth).Get)
	srv := httptest.NewServer(r)
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/events"

	hostHdr := http.Header{}
	hostHdr.Set("Cookie", handler.HostCookie+"="+hostToken)
	hostConn, _, err := gorilla.DefaultDialer.Dial(wsURL, hostHdr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hostConn.Close() }()
	hdr := http.Header{}
	hdr.Set("Cookie", handler.SessionCookie+"="+session)
	devConn, _, err := gorilla.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = devConn.Close() }()

	// Drain the device's own queued device.connected broadcast.
	_ = devConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	for {
		if _, _, err := devConn.ReadMessage(); err != nil {
			break
		}
	}

	hub.BroadcastHost(websocket.Event{Type: "host.network_changed", Data: map[string]any{"primary_url": "http://10.0.0.2:8787"}})

	_ = hostConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	for {
		_, msg, err := hostConn.ReadMessage()
		if err != nil {
			t.Fatalf("host should receive network_changed: %v", err)
		}
		if strings.Contains(string(msg), "host.network_changed") {
			break
		}
	}
	_ = devConn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	if _, _, err := devConn.ReadMessage(); err == nil {
		t.Error("device must not receive host-only events")
	}
}

func TestWebSocketAuthAndCleanup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := repository.New()
	pairingSvc := service.NewPairing(repo, time.Hour)
	deviceSvc := service.NewDevice(repo)
	hostAuth := service.NewHostAuth(repo, time.Hour)
	hostToken, err := hostAuth.Setup("1234")
	if err != nil {
		t.Fatal(err)
	}
	hub := websocket.NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))

	token, _, _ := pairingSvc.CreatePairing(context.Background())
	device, session, err := pairingSvc.Join(context.Background(), service.JoinInput{Token: token, Name: "Pixel", Platform: "android"})
	if err != nil {
		t.Fatal(err)
	}
	_ = middleware.AuthRequired // exercised via cookie path below

	r := gin.New()
	r.GET("/api/v1/events", handler.NewEvents(deviceSvc, hub).WithHostAuth(hostAuth).Get)
	srv := httptest.NewServer(r)
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/events"

	// Bad cookie -> upgrade rejected.
	hdr := http.Header{}
	hdr.Set("Cookie", handler.SessionCookie+"=bogus")
	if _, resp, err := gorilla.DefaultDialer.Dial(wsURL, hdr); err == nil {
		t.Fatal("bad cookie should not connect")
	} else if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad cookie: err=%v status=%v", err, resp)
	}

	// Valid device cookie connects; registered in hub.
	hdr.Set("Cookie", handler.SessionCookie+"="+session)
	conn, _, err := gorilla.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatalf("device dial: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !hub.IsConnected(device.ID) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !hub.IsConnected(device.ID) {
		t.Fatal("device not registered in hub")
	}

	// No cookie -> upgrade rejected (host connections need a host session).
	if _, resp, err := gorilla.DefaultDialer.Dial(wsURL, nil); err == nil {
		t.Fatal("no cookie should not connect")
	} else if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no cookie: err=%v status=%v", err, resp)
	}

	// Host cookie connects.
	hostHdr := http.Header{}
	hostHdr.Set("Cookie", handler.HostCookie+"="+hostToken)
	hostConn, _, err := gorilla.DefaultDialer.Dial(wsURL, hostHdr)
	if err != nil {
		t.Fatalf("host dial: %v", err)
	}
	defer hostConn.Close()

	// App-level ping gets a pong reply.
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := conn.WriteMessage(gorilla.TextMessage, []byte(`{"type":"ping"}`)); err != nil {
		t.Fatal(err)
	}
	// Skip any server events until pong (or fail on timeout).
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("waiting for pong: %v", err)
		}
		if strings.Contains(string(msg), `"pong"`) {
			break
		}
	}

	// Close device conn -> hub cleans up.
	_ = conn.Close()
	deadline = time.Now().Add(2 * time.Second)
	for hub.IsConnected(device.ID) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if hub.IsConnected(device.ID) {
		t.Error("device still registered after disconnect")
	}
}
