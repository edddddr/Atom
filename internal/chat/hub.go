package chat

import "log/slog"

type roomMessage struct {
	room string
	data []byte
}

type Hub struct {
	register   chan *Client
	unregister chan *Client
	broadcast  chan roomMessage
	rooms      map[string]map[*Client]struct{} // touched ONLY by Run
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan roomMessage),
		rooms:      make(map[string]map[*Client]struct{}),
	}
}

// Run is the owner goroutine. Start it once with `go hub.Run()`.
// It runs for the life of the process; graceful shutdown is Lesson 4.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
							// room_1
			members := h.rooms[c.room]
			if members == nil {
				// [*]->{} whcih holds a pointer and empty struct
				members = make(map[*Client]struct{})
				// room_1 = []	
				h.rooms[c.room] = members
			}
			members[c] = struct{}{}

		case c := <-h.unregister:
			h.remove(c)

		case m := <-h.broadcast:
			for c := range h.rooms[m.room] {
				select {
				case c.send <- m.data: // queued for the write pump
				default: // buffer full: client can't keep up
					slog.Warn("evicting slow client", "room", c.room, "name", c.name)
					h.remove(c)
				}
			}
		}
	}
}

// remove is idempotent, so eviction followed by the read pump's
// unregister can't close c.send twice.
func (h *Hub) remove(c *Client) {
	members, ok := h.rooms[c.room]
	if !ok {
		return
	}
	if _, ok := members[c]; !ok {
		return
	}
	delete(members, c)
	close(c.send)
	if len(members) == 0 {
		delete(h.rooms, c.room)
	}
}