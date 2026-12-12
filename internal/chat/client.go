package chat

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	room string
	name string
	send chan []byte // bounded outbound queue
}

// ServeWS upgrades the request and runs the client until it disconnects.
// No auth yet (that's Lesson 2): identity comes from the query string.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	room := r.URL.Query().Get("room")
	name := r.URL.Query().Get("name")
	if room == "" || name == "" || len(room) > 64 || len(name) > 32 {
		http.Error(w, "room and name are required", http.StatusBadRequest)
		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		slog.Warn("websocket accept failed", "err", err)
		return
	}
	defer conn.CloseNow()

	ctx := r.Context()
	c := &Client{hub: h, conn: conn, room: room, name: name, send: make(chan []byte, 16)}
	h.register <- c
	go c.writePump(ctx)
	c.readPump(ctx) // blocks until the client is gone
}

func (c *Client) readPump(ctx context.Context) {
	defer func() { c.hub.unregister <- c }()
	c.conn.SetReadLimit(4096)
	for {
		_, data, err := c.conn.Read(ctx)
		if err != nil {
			slog.InfoContext(ctx, "client gone", "name", c.name,
				"close_status", websocket.CloseStatus(err))
			return
		}
		c.hub.broadcast <- roomMessage{room: c.room, data: []byte(c.name + ": " + string(data))}
	}
}

func (c *Client) writePump(ctx context.Context) {
	defer c.conn.CloseNow()
	for msg := range c.send { // ends when the hub closes c.send
		wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := c.conn.Write(wctx, websocket.MessageText, msg)
		cancel()
		if err != nil {
			slog.WarnContext(ctx, "write failed", "name", c.name, "err", err)
			return
		}
	}
}
