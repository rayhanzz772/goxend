package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"gobridge/internal/domain"
	"gobridge/internal/service"
)

const SessionCookie = "gobridge_session"

// AdvertiseProvider returns the primary advertise base URL and all candidate
// bases (primary first), reflecting current network state.
type AdvertiseProvider func() (primary string, candidates []string)

type Pairing struct {
	svc      *service.PairingService
	provider AdvertiseProvider
}

func NewPairing(svc *service.PairingService, provider AdvertiseProvider) *Pairing {
	return &Pairing{svc: svc, provider: provider}
}

func (h *Pairing) Create(c *gin.Context) {
	token, expiresAt, err := h.svc.CreatePairing(c.Request.Context())
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error")
		return
	}
	primary, candidates := h.provider()
	urls := make([]string, 0, len(candidates))
	for _, base := range candidates {
		urls = append(urls, base+"/pair?token="+token)
	}
	OK(c, http.StatusCreated, "Pairing session created", gin.H{
		"pairing_url":  primary + "/pair?token=" + token,
		"pairing_urls": urls,
		"expires_at":   expiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

type joinRequest struct {
	Token      string `json:"token" binding:"required"`
	Name       string `json:"name"`
	Platform   string `json:"platform"`
	DeviceType string `json:"device_type"`
}

func (h *Pairing) Join(c *gin.Context) {
	var req joinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		return
	}
	device, sessionToken, err := h.svc.Join(c.Request.Context(), service.JoinInput{
		Token: req.Token, Name: req.Name, Platform: req.Platform, DeviceType: req.DeviceType,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPairingExpired):
			Fail(c, http.StatusGone, "PAIRING_EXPIRED", "Pairing code expired. Ask the host for a new QR code.")
		case errors.Is(err, domain.ErrPairingUsed):
			Fail(c, http.StatusConflict, "PAIRING_USED", "This pairing code has already been used.")
		case errors.Is(err, domain.ErrPairingInvalid):
			Fail(c, http.StatusBadRequest, "PAIRING_INVALID", "Invalid pairing code.")
		default:
			Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error")
		}
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, sessionToken, int(h.svc.SessionTTL().Seconds()), "/", "", false, true)
	OK(c, http.StatusCreated, "Paired successfully", DeviceDTO(device, false))
}

func ClearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookie, "", -1, "/", "", false, true)
}
