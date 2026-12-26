package handler_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"gobridge/internal/handler"
	"gobridge/internal/middleware"
	"gobridge/internal/repository"
	"gobridge/internal/service"
	"gobridge/internal/transport/websocket"
)

type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code string `json:"code"`
	} `json:"error"`
}

func setupRouter() (*gin.Engine, *websocket.Hub) {
	gin.SetMode(gin.TestMode)
	repo := repository.New()
	pairingSvc := service.NewPairing(repo, time.Hour)
	deviceSvc := service.NewDevice(repo)
	hub := websocket.NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))

	r := gin.New()
	provider := func() (string, []string) { return "http://127.0.0.1:8787", []string{"http://127.0.0.1:8787"} }
	r.POST("/api/v1/pairing", handler.NewPairing(pairingSvc, provider).Create)
	r.POST("/api/v1/pairing/join", handler.NewPairing(pairingSvc, provider).Join)
	r.GET("/api/v1/devices/me", middleware.AuthRequired(deviceSvc), handler.NewDevice(deviceSvc, hub).Me)
	r.DELETE("/api/v1/devices/:id", handler.NewDevice(deviceSvc, hub).Delete)
	return r, hub
}

func doJSON(t *testing.T, r *gin.Engine, method, path, cookie, body string) (*httptest.ResponseRecorder, envelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: handler.SessionCookie, Value: cookie})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var env envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s %s: bad json %v: %s", method, path, err, w.Body)
	}
	return w, env
}

func TestPairingFlowAndRevocation(t *testing.T) {
	r, _ := setupRouter()

	// Invalid token rejected.
	w, env := doJSON(t, r, "POST", "/api/v1/pairing/join", "", `{"token":"nope"}`)
	if w.Code != http.StatusBadRequest || env.Error == nil || env.Error.Code != "PAIRING_INVALID" {
		t.Fatalf("invalid join: %d %+v", w.Code, env)
	}

	// Host generates pairing.
	w, env = doJSON(t, r, "POST", "/api/v1/pairing", "", "")
	if w.Code != http.StatusCreated {
		t.Fatalf("create pairing: %d %s", w.Code, w.Body)
	}
	var pairing struct {
		PairingURL string `json:"pairing_url"`
		ExpiresAt  string `json:"expires_at"`
	}
	if err := json.Unmarshal(env.Data, &pairing); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(pairing.PairingURL)
	if err != nil {
		t.Fatal(err)
	}
	token := u.Query().Get("token")
	if token == "" || u.Path != "/pair" {
		t.Fatalf("bad pairing url: %s", pairing.PairingURL)
	}

	// /me without cookie -> 401.
	w, _ = doJSON(t, r, "GET", "/api/v1/devices/me", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("me unauthenticated: %d", w.Code)
	}

	// Device joins.
	w, env = doJSON(t, r, "POST", "/api/v1/pairing/join", "", `{"token":"`+token+`","name":"Pixel","platform":"android"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("join: %d %s", w.Code, w.Body)
	}
	var device struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(env.Data, &device); err != nil {
		t.Fatal(err)
	}
	var sessionCookie string
	for _, c := range w.Result().Cookies() {
		if c.Name == handler.SessionCookie {
			sessionCookie = c.Value
			if !c.HttpOnly {
				t.Error("session cookie must be HttpOnly")
			}
		}
	}
	if sessionCookie == "" {
		t.Fatal("no session cookie set")
	}

	// Reused token -> 409.
	w, env = doJSON(t, r, "POST", "/api/v1/pairing/join", "", `{"token":"`+token+`"}`)
	if w.Code != http.StatusConflict || env.Error.Code != "PAIRING_USED" {
		t.Errorf("reuse: %d %+v", w.Code, env)
	}

	// /me works with cookie.
	w, env = doJSON(t, r, "GET", "/api/v1/devices/me", sessionCookie, "")
	if w.Code != http.StatusOK || !env.Success {
		t.Fatalf("me: %d %s", w.Code, w.Body)
	}

	// Host revokes -> /me 401 immediately.
	w, _ = doJSON(t, r, "DELETE", "/api/v1/devices/"+device.ID, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("revoke: %d", w.Code)
	}
	w, _ = doJSON(t, r, "GET", "/api/v1/devices/me", sessionCookie, "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("me after revoke: %d, want 401", w.Code)
	}
}
