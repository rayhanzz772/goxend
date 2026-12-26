package handler_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"goxend/internal/domain"
	"goxend/internal/handler"
	"goxend/internal/middleware"
	"goxend/internal/repository"
	"goxend/internal/service"
	"goxend/internal/storage"
	"goxend/internal/transport/websocket"
)

type transferEnv struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code string `json:"code"`
	} `json:"error"`
}

type flowSetup struct {
	r              *gin.Engine
	deviceA, sessA string
	deviceB, sessB string
	hostSess       string
}

func setupFlow(t *testing.T) flowSetup {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := repository.New()
	pairingSvc := service.NewPairing(repo, time.Hour)
	deviceSvc := service.NewDevice(repo)
	hostAuth := service.NewHostAuth(repo, time.Hour)
	hostSess, err := hostAuth.Setup("1234")
	if err != nil {
		t.Fatal(err)
	}
	_ = websocket.NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	transferSvc := service.NewTransferService(repo, st, 1<<20, 3, nil)

	join := func(name string) (string, string) {
		token, _, err := pairingSvc.CreatePairing(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		d, sess, err := pairingSvc.Join(context.Background(), service.JoinInput{Token: token, Name: name, Platform: "android"})
		if err != nil {
			t.Fatal(err)
		}
		return d.ID, sess
	}
	aID, aSess := join("Phone A")
	bID, bSess := join("Phone B")

	r := gin.New()
	r.Use(middleware.Actor(deviceSvc, hostAuth))
	r.POST("/api/v1/transfers", handler.NewTransfer(transferSvc).Create)
	r.GET("/api/v1/transfers", handler.NewTransfer(transferSvc).List)
	r.GET("/api/v1/transfers/:id", handler.NewTransfer(transferSvc).Get)
	r.POST("/api/v1/transfers/:id/accept", handler.NewTransfer(transferSvc).Accept)
	r.POST("/api/v1/transfers/:id/reject", handler.NewTransfer(transferSvc).Reject)
	r.PUT("/api/v1/transfers/:id/content", handler.NewTransfer(transferSvc).Upload)
	r.GET("/api/v1/transfers/:id/content", handler.NewTransfer(transferSvc).Download)
	r.DELETE("/api/v1/transfers/:id", handler.NewTransfer(transferSvc).Cancel)
	return flowSetup{r: r, deviceA: aID, sessA: aSess, deviceB: bID, sessB: bSess, hostSess: hostSess}
}

func (f flowSetup) call(t *testing.T, method, path, cookie, body string) (*httptest.ResponseRecorder, transferEnv) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != "" {
		name := handler.SessionCookie
		if cookie == f.hostSess {
			name = handler.HostCookie
		}
		req.AddCookie(&http.Cookie{Name: name, Value: cookie})
	}
	w := httptest.NewRecorder()
	f.r.ServeHTTP(w, req)
	var env transferEnv
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	return w, env
}

func TestTransferFlowBothDirections(t *testing.T) {
	f := setupFlow(t)
	host := domain.HostDeviceID
	_ = host

	// Host -> Phone A
	w, env := f.call(t, "POST", "/api/v1/transfers", f.hostSess, `{"recipient_id":"`+f.deviceA+`","file_name":"hello.txt","file_size":5,"mime_type":"text/plain"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var tr domain.Transfer
	if err := json.Unmarshal(env.Data, &tr); err != nil {
		t.Fatal(err)
	}
	if tr.Status != domain.StatusPending || tr.SenderID != host {
		t.Fatalf("unexpected transfer: %+v", tr)
	}
	// Third device cannot see it.
	w, _ = f.call(t, "GET", "/api/v1/transfers/"+tr.ID, f.sessB, "")
	if w.Code != http.StatusNotFound {
		t.Errorf("third-party get: %d want 404", w.Code)
	}
	// Phone A accepts; host uploads; phone A downloads.
	w, _ = f.call(t, "POST", "/api/v1/transfers/"+tr.ID+"/accept", f.sessA, "")
	if w.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	w, _ = f.call(t, "PUT", "/api/v1/transfers/"+tr.ID+"/content", f.sessA, "hello")
	if w.Code != http.StatusForbidden {
		t.Errorf("recipient upload: %d want 403", w.Code)
	}
	w, env = f.call(t, "PUT", "/api/v1/transfers/"+tr.ID+"/content", f.hostSess, "hello")
	if w.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	var done domain.Transfer
	_ = json.Unmarshal(env.Data, &done)
	helloHash := sha256.Sum256([]byte("hello"))
	if done.SHA256 != hex.EncodeToString(helloHash[:]) || done.Status != domain.StatusCompleted {
		t.Errorf("done: %+v", done)
	}
	w, _ = f.call(t, "GET", "/api/v1/transfers/"+tr.ID+"/content", f.hostSess, "")
	if w.Code != http.StatusForbidden {
		t.Errorf("sender download: %d want 403", w.Code)
	}
	w, _ = f.call(t, "GET", "/api/v1/transfers/"+tr.ID+"/content", f.sessA, "")
	if w.Code != http.StatusOK || w.Body.String() != "hello" {
		t.Errorf("download: %d %q", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Content-Disposition"), "hello.txt") {
		t.Errorf("content-disposition: %q", w.Header().Get("Content-Disposition"))
	}

	// Phone A -> Host (reverse)
	w, env = f.call(t, "POST", "/api/v1/transfers", f.sessA, `{"recipient_id":"host","file_name":"photo.jpg","file_size":4,"mime_type":"image/jpeg"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create reverse: %d %s", w.Code, w.Body)
	}
	var tr2 domain.Transfer
	_ = json.Unmarshal(env.Data, &tr2)
	w, _ = f.call(t, "POST", "/api/v1/transfers/"+tr2.ID+"/accept", f.hostSess, "")
	if w.Code != http.StatusOK {
		t.Fatalf("host accept: %d %s", w.Code, w.Body)
	}
	w, _ = f.call(t, "PUT", "/api/v1/transfers/"+tr2.ID+"/content", f.sessA, "jpeg")
	if w.Code != http.StatusOK {
		t.Fatalf("reverse upload: %d %s", w.Code, w.Body)
	}
	w, _ = f.call(t, "GET", "/api/v1/transfers/"+tr2.ID+"/content", f.hostSess, "")
	if w.Code != http.StatusOK || w.Body.String() != "jpeg" {
		t.Errorf("host download: %d %q", w.Code, w.Body.String())
	}

	// Reject path on a fresh transfer.
	w, env = f.call(t, "POST", "/api/v1/transfers", f.hostSess, `{"recipient_id":"`+f.deviceA+`","file_name":"no.exe","file_size":1}`)
	_ = json.Unmarshal(env.Data, &tr)
	w, env = f.call(t, "POST", "/api/v1/transfers/"+tr.ID+"/reject", f.sessA, "")
	if w.Code != http.StatusOK || env.Success != true {
		t.Fatalf("reject: %d %s", w.Code, w.Body)
	}
}
