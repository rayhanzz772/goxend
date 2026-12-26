package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/api/v1/health", NewHealth("GoBridge", "0.1.0").Get)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	var body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Status  string `json:"status"`
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"data"`
		Meta *any `json:"meta"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "GoBridge is running" || body.Data.Status != "healthy" || body.Data.Name != "GoBridge" || body.Data.Version != "0.1.0" || body.Meta != nil {
		t.Errorf("unexpected body: %+v", body)
	}
}
