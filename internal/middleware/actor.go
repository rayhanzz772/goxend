package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gobridge/internal/domain"
	"gobridge/internal/handler"
)

// Actor resolves the request actor for transfer endpoints:
// a valid session cookie -> that device; no cookie -> the LAN-trusted host pseudo-device.
// An invalid cookie is rejected (401), never downgraded to host.
func Actor(v SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie(handler.SessionCookie)
		if err != nil {
			c.Set("actor_id", domain.HostDeviceID)
			c.Next()
			return
		}
		device, err := v.ValidateSession(c.Request.Context(), cookie)
		if err != nil {
			handler.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			c.Abort()
			return
		}
		c.Set("actor_id", device.ID)
		c.Set("device", device)
		c.Next()
	}
}
