package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"goxend/internal/domain"
	"goxend/internal/handler"
)

// HostSessionValidator validates a host session token.
type HostSessionValidator interface {
	ValidateHostSession(ctx context.Context, token string) error
}

// HostRequired guards host-only endpoints via the host session cookie.
func HostRequired(v HostSessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(handler.HostCookie)
		if err != nil || token == "" || v.ValidateHostSession(c.Request.Context(), token) != nil {
			handler.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Host authentication required")
			c.Abort()
			return
		}
		c.Set("actor_id", domain.HostDeviceID)
		c.Next()
	}
}
