package main

import (
	"encoding/json"
	"sync"
)

const recentMax = 1000

// Hub fans events out to the panel's pages and keeps the latest frames for
// one that has just opened. A page that cannot keep up loses events, never
// holds up the link.
type Hub struct {
	mu     sync.Mutex
	subs   map[chan []byte]struct{}
	recent []Event
}

func NewHub() *Hub { return &Hub{subs: map[chan []byte]struct{}{}} }

func (h *Hub) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 4096)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

// Publish sends one server-sent event; a "frame" event is also kept.
func (h *Hub) Publish(name string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	msg := append(append([]byte("event: "+name+"\ndata: "), b...), '\n', '\n')
	h.mu.Lock()
	defer h.mu.Unlock()
	if e, ok := v.(Event); ok {
		e.Kind, e.Signal = nil, nil
		h.recent = append(h.recent, e)
		if len(h.recent) > recentMax {
			h.recent = append(h.recent[:0], h.recent[len(h.recent)-recentMax:]...)
		}
	}
	for ch := range h.subs {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (h *Hub) Recent() []Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]Event(nil), h.recent...)
}
