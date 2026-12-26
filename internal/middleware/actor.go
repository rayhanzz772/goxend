package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"goxend/internal/domain"
	"goxend/internal/handler"
)

// Actor resolves the request actor for transfer endpoints:
// a valid host cookie -> host; a valid device cookie -> that device;
// anything else (including no cookie) -> 401.
func Actor(v SessionValidator, hv HostSessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token, err := c.Cookie(handler.HostCookie); err == nil && token != "" {
			if hv == nil || hv.ValidateHostSession(c.Request.Context(), token) != nil {
				handler.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				c.Abort()
				return
			}
			c.Set("actor_id", domain.HostDeviceID)
			c.Next()
			return
		}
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
		c.Set("actor_id", device.ID)
		c.Set("device", device)
		c.Next()
	}
}
