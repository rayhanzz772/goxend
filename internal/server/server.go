package server

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gobridge/internal/config"
	"gobridge/internal/handler"
	"gobridge/internal/middleware"
)

type Deps struct {
	Health    *handler.Health
	Pairing   *handler.Pairing
	Devices   *handler.Device
	Events    *handler.Events
	Auth      gin.HandlerFunc
	Transfers *handler.Transfer
	Actor     gin.HandlerFunc
}

func New(cfg config.Config, logger *slog.Logger, deps Deps, staticFS fs.FS) *http.Server {
	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(middleware.Recovery(logger), middleware.RequestID(), middleware.SecurityHeaders(), middleware.RequestLogger(logger))

	api := r.Group("/api/v1")
	api.GET("/health", deps.Health.Get)
	api.POST("/pairing", deps.Pairing.Create)
	api.POST("/pairing/join", deps.Pairing.Join)
	api.GET("/cert", deps.Pairing.Cert)
	// Host-side device management is LAN-trusted in Phase 2 (no host credential yet).
	api.GET("/devices", deps.Devices.List)
	api.GET("/devices/me", deps.Auth, deps.Devices.Me)
	api.DELETE("/devices/:id", deps.Devices.Delete)
	api.GET("/events", deps.Events.Get)

	transfers := api.Group("/transfers", deps.Actor)
	transfers.POST("", deps.Transfers.Create)
	transfers.GET("", deps.Transfers.List)
	transfers.GET("/:id", deps.Transfers.Get)
	transfers.POST("/:id/accept", deps.Transfers.Accept)
	transfers.POST("/:id/reject", deps.Transfers.Reject)
	transfers.PUT("/:id/content", deps.Transfers.Upload)
	transfers.GET("/:id/content", deps.Transfers.Download)
	transfers.DELETE("/:id", deps.Transfers.Cancel)

	r.NoRoute(serveStatic(staticFS))

	return &http.Server{
		Addr:              cfg.Addr(),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// serveStatic serves the embedded frontend with SPA fallback.
// Unknown /api/ paths get the standard JSON 404, never the SPA.
func serveStatic(fsys fs.FS) gin.HandlerFunc {
	fileServer := http.FileServer(http.FS(fsys))
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") || path == "/api" {
			handler.Fail(c, http.StatusNotFound, "NOT_FOUND", "Not found")
			return
		}
		name := strings.TrimPrefix(path, "/")
		if name == "" {
			name = "index.html"
		}
		if f, err := fsys.Open(name); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}
		// SPA fallback: serve index.html directly (FileServer would 301 /index.html -> /, looping here).
		index, err := fs.ReadFile(fsys, "index.html")
		if err != nil {
			handler.Fail(c, http.StatusNotFound, "NOT_FOUND", "Not found")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	}
}
