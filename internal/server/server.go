package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"go-template/internal/handler"
	commenthandler "go-template/internal/handler/comment"
	notehandler "go-template/internal/handler/note"
)

func New(mode, port string, notes *notehandler.Note, comment *commenthandler.Comment) *http.Server {
	gin.SetMode(mode)

	router := gin.Default()
	router.GET("/healthz", handler.Health)

	v1 := router.Group("/v1")
	{
		v1.POST("/notes", notes.Create)
		v1.GET("/notes", notes.List)
		v1.GET("/notes/:id", notes.Get)
		v1.PATCH("/notes/:id", notes.Update)
		v1.DELETE("/notes/:id", notes.Delete)

		v1.POST("/comments", comment.Create)
		v1.GET("/comments", comment.List)
		v1.GET("/comments/:id", comment.Get)
		v1.PATCH("/comments/:id", comment.Update)
		v1.DELETE("/comments/:id", comment.Delete)
	}

	return &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
