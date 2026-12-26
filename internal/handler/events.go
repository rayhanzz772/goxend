package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	gorilla "github.com/gorilla/websocket"

	"gobridge/internal/service"
	"gobridge/internal/transport/websocket"
)

const readTimeout = 45 * time.Second

type clientFrame struct {
	Type string `json:"type"`
}

var upgrader = gorilla.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// LAN-only app served from one origin; requests arrive same-origin in practice.
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Events struct {
	devices *service.DeviceService
	hub     *websocket.Hub
}

func NewEvents(devices *service.DeviceService, hub *websocket.Hub) *Events {
	return &Events{devices: devices, hub: hub}
}

// Get upgrades to WebSocket. A valid device cookie registers a device connection;
// no cookie registers a host (dashboard) connection — LAN-trusted in Phase 2.
// An invalid cookie is rejected, never downgraded to host.
func (h *Events) Get(c *gin.Context) {
	deviceID := ""
	if cookie, err := c.Cookie(SessionCookie); err == nil {
		device, err := h.devices.ValidateSession(c.Request.Context(), cookie)
		if err != nil {
			Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}
		deviceID = device.ID
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	client := h.hub.Register(conn, deviceID)

	if deviceID != "" {
		device, _ := h.devices.ValidateSession(c.Request.Context(), cookieToken(c))
		if device != nil {
			h.hub.Broadcast(websocket.DeviceEvent(device.ID, device.Name, device.Platform, true))
		}
	}

	conn.SetReadLimit(4096)
	conn.SetReadDeadline(time.Now().Add(readTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(readTimeout))
	})
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var frame clientFrame
		if json.Unmarshal(msg, &frame) == nil && frame.Type == "ping" {
			client.Send(websocket.Event{Type: "pong"})
		}
	}

	if h.hub.Unregister(client) && deviceID != "" {
		h.hub.Broadcast(websocket.DeviceEvent(deviceID, "", "", false))
	}
}

func cookieToken(c *gin.Context) string {
	v, _ := c.Cookie(SessionCookie)
	return v
}
