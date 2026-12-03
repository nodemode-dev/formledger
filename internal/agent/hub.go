package agent

import (
	"encoding/json"
	"sync"
	"time"
)

type event struct {
	name string
	data []byte
}

type client struct {
	user   string
	window bool
	since  time.Time
	ch     chan event
}

type hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

func newHub() *hub { return &hub{clients: map[*client]struct{}{}} }

func (h *hub) join(user string, window bool) *client {
	c := &client{user: user, window: window, since: time.Now(), ch: make(chan event, 64)}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	return c
}

func (h *hub) leave(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

func encode(name string, v any) event {
	b, _ := json.Marshal(v)
	return event{name: name, data: b}
}

func (h *hub) broadcast(name string, v any) {
	e := encode(name, v)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.ch <- e:
		default:
		}
	}
}

func (h *hub) toUser(user, name string, v any) int {
	e := encode(name, v)
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for c := range h.clients {
		if c.user != user || !c.window {
			continue
		}
		select {
		case c.ch <- e:
			n++
		default:
		}
	}
	return n
}

func (h *hub) toNewestWindow(user, name string, v any) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	var best *client
	for c := range h.clients {
		if c.user == user && c.window && (best == nil || c.since.After(best.since)) {
			best = c
		}
	}
	if best == nil {
		return false
	}
	select {
	case best.ch <- encode(name, v):
		return true
	default:
		return false
	}
}

func (h *hub) windows(user string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for c := range h.clients {
		if c.user == user && c.window {
			n++
		}
	}
	return n
}
