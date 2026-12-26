package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"goxend/internal/domain"
	"goxend/internal/service"
)

type Host struct {
	auth *service.HostAuth
}

func NewHost(auth *service.HostAuth) *Host { return &Host{auth: auth} }

// Status reports whether a PIN is set and whether the caller holds a valid host session.
func (h *Host) Status(c *gin.Context) {
	authenticated := false
	if token, err := c.Cookie(HostCookie); err == nil && token != "" {
		authenticated = h.auth.ValidateHostSession(c.Request.Context(), token) == nil
	}
	OK(c, http.StatusOK, "Host status", gin.H{
		"pin_set":       h.auth.PINSet(),
		"authenticated": authenticated,
	})
}

type pinRequest struct {
	PIN string `json:"pin" binding:"required"`
}

func (h *Host) Setup(c *gin.Context) {
	var req pinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		return
	}
	token, err := h.auth.Setup(req.PIN)
	if err != nil {
		writeHostError(c, err)
		return
	}
	h.setCookie(c, token)
	OK(c, http.StatusCreated, "Host PIN set", gin.H{"authenticated": true})
}

func (h *Host) Auth(c *gin.Context) {
	var req pinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		return
	}
	token, err := h.auth.Authenticate(req.PIN, c.ClientIP())
	if err != nil {
		writeHostError(c, err)
		return
	}
	h.setCookie(c, token)
	OK(c, http.StatusOK, "Host authenticated", gin.H{"authenticated": true})
}

func (h *Host) Logout(c *gin.Context) {
	if token, err := c.Cookie(HostCookie); err == nil {
		h.auth.RevokeHostSession(token)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(HostCookie, "", -1, "/", "", c.Request.TLS != nil, true)
	OK(c, http.StatusOK, "Host logged out", gin.H{"authenticated": false})
}

func (h *Host) setCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(HostCookie, token, int(h.auth.TTL().Seconds()), "/", "", c.Request.TLS != nil, true)
}

func writeHostError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrPINFormat):
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "PIN must be 4-8 digits")
	case errors.Is(err, domain.ErrHostPINAlreadySet):
		Fail(c, http.StatusConflict, "PIN_ALREADY_SET", "Host PIN is already set")
	case errors.Is(err, domain.ErrHostPINNotSet):
		Fail(c, http.StatusConflict, "PIN_NOT_SET", "Host PIN is not set")
	case errors.Is(err, domain.ErrHostRateLimited):
		Fail(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many PIN attempts; try again shortly")
	case errors.Is(err, domain.ErrHostPINInvalid):
		Fail(c, http.StatusUnauthorized, "INVALID_PIN", "Incorrect PIN")
	default:
		Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error")
	}
}
