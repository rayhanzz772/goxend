package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Health struct {
	name    string
	version string
}

func NewHealth(name, version string) *Health {
	return &Health{name: name, version: version}
}

func (h *Health) Get(c *gin.Context) {
	OK(c, http.StatusOK, "GoBridge is running", gin.H{
		"status":  "healthy",
		"name":    h.name,
		"version": h.version,
	})
}
