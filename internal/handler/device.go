package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"goxend/internal/domain"
	"goxend/internal/service"
	"goxend/internal/transport/websocket"
)

type Device struct {
	svc *service.DeviceService
	hub *websocket.Hub
}

func NewDevice(svc *service.DeviceService, hub *websocket.Hub) *Device {
	return &Device{svc: svc, hub: hub}
}

func DeviceDTO(d *domain.Device, connected bool) gin.H {
	return gin.H{
		"id":           d.ID,
		"name":         d.Name,
		"platform":     d.Platform,
		"device_type":  d.DeviceType,
		"created_at":   d.CreatedAt,
		"last_seen_at": d.LastSeenAt,
		"connected":    connected,
	}
}

// List is host-side (LAN-trusted in Phase 2, see docs/architecture.md).
func (h *Device) List(c *gin.Context) {
	devices := h.svc.List(c.Request.Context())
	out := make([]gin.H, 0, len(devices))
	for _, d := range devices {
		out = append(out, DeviceDTO(d, h.hub.IsConnected(d.ID)))
	}
	OK(c, http.StatusOK, "Devices listed", out)
}

func (h *Device) Me(c *gin.Context) {
	d, _ := c.Get("device")
	device := d.(*domain.Device)
	OK(c, http.StatusOK, "Current device", DeviceDTO(device, h.hub.IsConnected(device.ID)))
}

// Delete revokes a device: sessions die, live WS connections close immediately.
// The host may revoke any device; a paired device may only disconnect itself.
func (h *Device) Delete(c *gin.Context) {
	id := c.Param("id")
	if d, ok := c.Get("device"); ok && d.(*domain.Device).ID != id {
		Fail(c, http.StatusForbidden, "FORBIDDEN", "Devices can only disconnect themselves")
		return
	}
	if err := h.svc.Revoke(c.Request.Context(), id); err != nil {
		if errors.Is(err, domain.ErrDeviceNotFound) {
			Fail(c, http.StatusNotFound, "DEVICE_NOT_FOUND", "Device not found")
			return
		}
		Fail(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error")
		return
	}
	h.hub.CloseDevice(id)
	if me, ok := c.Get("device"); ok && me.(*domain.Device).ID == id {
		ClearSessionCookie(c)
	}
	OK(c, http.StatusOK, "Device revoked", gin.H{"id": id})
}
