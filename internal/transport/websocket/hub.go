package websocket

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	gorilla "github.com/gorilla/websocket"

	"gobridge/internal/domain"
)

const (
	pingInterval = 15 * time.Second
	writeWait    = 10 * time.Second
)

type Event struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Data      any    `json:"data"`
}

func DeviceEvent(deviceID, name, platform string, connected bool) Event {
	typ := "device.disconnected"
	if connected {
		typ = "device.connected"
	}
	return Event{Type: typ, Data: map[string]any{
		"device_id": deviceID, "name": name, "platform": platform, "connected": connected,
	}}
}

type Client struct {
	conn     *gorilla.Conn
	deviceID string // "" = host dashboard connection
	mu       sync.Mutex
	done     chan struct{}
	once     sync.Once
}

// Hub tracks live WebSocket clients. Safe for concurrent use.
type Hub struct {
	mu       sync.Mutex
	clients  map[*Client]struct{}
	byDevice map[string]map[*Client]struct{}
	logger   *slog.Logger
}

func NewHub(logger *slog.Logger) *Hub {
	return &Hub{
		clients:  make(map[*Client]struct{}),
		byDevice: make(map[string]map[*Client]struct{}),
		logger:   logger,
	}
}

func (h *Hub) Register(conn *gorilla.Conn, deviceID string) *Client {
	c := &Client{conn: conn, deviceID: deviceID, done: make(chan struct{})}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	if deviceID != "" {
		if h.byDevice[deviceID] == nil {
			h.byDevice[deviceID] = make(map[*Client]struct{})
		}
		h.byDevice[deviceID][c] = struct{}{}
	}
	h.mu.Unlock()
	go c.pingLoop(h)
	return c
}

// Unregister removes the client; reports whether its device has no connections left.
func (h *Hub) Unregister(c *Client) (deviceGone bool) {
	c.once.Do(func() { close(c.done) })
	_ = c.conn.Close()
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
	if c.deviceID == "" {
		return false
	}
	delete(h.byDevice[c.deviceID], c)
	if len(h.byDevice[c.deviceID]) == 0 {
		delete(h.byDevice, c.deviceID)
		return true
	}
	return false
}

func (h *Hub) IsConnected(deviceID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.byDevice[deviceID]) > 0
}

func (h *Hub) Broadcast(e Event) {
	data := marshal(e)
	h.mu.Lock()
	targets := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		targets = append(targets, c)
	}
	h.mu.Unlock()
	for _, c := range targets {
		c.write(data)
	}
}

// SendToParticipants delivers e only to the sender/recipient device clients
// (and host-dashboard clients when either side is the host). Never broadcast-all.
func (h *Hub) SendToParticipants(senderID, recipientID string, e Event) {
	data := marshal(e)
	h.mu.Lock()
	seen := make(map[*Client]bool)
	var targets []*Client
	add := func(c *Client) {
		if !seen[c] {
			seen[c] = true
			targets = append(targets, c)
		}
	}
	for _, id := range []string{senderID, recipientID} {
		if id == domain.HostDeviceID {
			for c := range h.clients {
				if c.deviceID == "" {
					add(c)
				}
			}
		} else {
			for c := range h.byDevice[id] {
				add(c)
			}
		}
	}
	h.mu.Unlock()
	for _, c := range targets {
		c.write(data)
	}
}

// CloseDevice notifies then closes every connection belonging to a device.
func (h *Hub) CloseDevice(deviceID string) {
	h.mu.Lock()
	targets := make([]*Client, 0, len(h.byDevice[deviceID]))
	for c := range h.byDevice[deviceID] {
		targets = append(targets, c)
	}
	h.mu.Unlock()

	revoked := Event{Type: "device.revoked", Data: map[string]any{"device_id": deviceID}}
	data := marshal(revoked)
	for _, c := range targets {
		c.write(data)
		h.Unregister(c)
	}
	h.Broadcast(revoked)
}

func marshal(e Event) []byte {
	if e.Timestamp == "" {
		e.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	data, err := json.Marshal(e)
	if err != nil {
		return []byte(`{"type":"error"}`)
	}
	return data
}

// Send delivers one event to a single client (e.g. pong replies).
func (c *Client) Send(e Event) {
	c.write(marshal(e))
}

// BroadcastHost delivers e only to host-dashboard clients (deviceID "").
func (h *Hub) BroadcastHost(e Event) {
	data := marshal(e)
	h.mu.Lock()
	var targets []*Client
	for c := range h.clients {
		if c.deviceID == "" {
			targets = append(targets, c)
		}
	}
	h.mu.Unlock()
	for _, c := range targets {
		c.write(data)
	}
}

func (c *Client) write(data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
	_ = c.conn.WriteMessage(gorilla.TextMessage, data)
}

func (c *Client) pingLoop(h *Hub) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			c.mu.Lock()
			err := c.conn.WriteControl(gorilla.PingMessage, nil, time.Now().Add(writeWait))
			c.mu.Unlock()
			if err != nil {
				h.logger.Debug("ws ping failed", "error", err)
				return
			}
		}
	}
}
