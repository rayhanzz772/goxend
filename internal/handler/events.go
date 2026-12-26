package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	gorilla "github.com/gorilla/websocket"

	"goxend/internal/service"
	"goxend/internal/transport/websocket"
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
	devices  *service.DeviceService
	hostAuth *service.HostAuth
	hub      *websocket.Hub
}

func NewEvents(devices *service.DeviceService, hub *websocket.Hub) *Events {
	return &Events{devices: devices, hub: hub}
}

// WithHostAuth enables host-cookie authentication for dashboard connections.
func (h *Events) WithHostAuth(hostAuth *service.HostAuth) *Events {
	h.hostAuth = hostAuth
	return h
}

// Get upgrades to WebSocket. A valid host cookie registers a host (dashboard)
// connection; a valid device cookie registers a device connection. Anything
// else (including no cookie) is rejected, never downgraded to host.
func (h *Events) Get(c *gin.Context) {
	deviceID := ""
	if token, err := c.Cookie(HostCookie); err == nil && token != "" {
		if h.hostAuth == nil || h.hostAuth.ValidateHostSession(c.Request.Context(), token) != nil {
			Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}
	} else if cookie, err := c.Cookie(SessionCookie); err == nil && cookie != "" {
		device, err := h.devices.ValidateSession(c.Request.Context(), cookie)
		if err != nil {
			Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}
		deviceID = device.ID
	} else {
		Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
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
