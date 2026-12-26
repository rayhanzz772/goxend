package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"gobridge/internal/domain"
	"gobridge/internal/handler"
)

type SessionValidator interface {
	ValidateSession(ctx context.Context, rawToken string) (*domain.Device, error)
}

// AuthRequired guards device-authenticated endpoints via the HttpOnly session cookie.
func AuthRequired(v SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie(handler.SessionCookie)
		if err != nil || cookie == "" {
			handler.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		device, err := v.ValidateSession(c.Request.Context(), cookie)
		if err != nil {
			handler.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		c.Set("device", device)
		c.Next()
	}
}
