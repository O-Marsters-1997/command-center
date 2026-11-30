// Package stream is the invalidation feed the loop and the web server share.
// An event names a topic that changed, never the state; clients refetch.
package stream

import "sync"

type Topic string

const (
	Tick     Topic = "tick"
	Projects Topic = "projects"
	Memory   Topic = "memory"
)

type Event struct {
	Seq   uint64 `json:"seq"`
	Topic Topic  `json:"topic"`
}

type Publisher interface{ Publish(Topic) }

// Discard is the Publisher for callers with no subscribers.
type Discard struct{}

func (Discard) Publish(Topic) {}

const subscriberBuffer = 16

// Hub fans events out to subscribers. A subscriber that falls a buffer behind
// is closed, so its client reconnects and refetches rather than missing a change.
type Hub struct {
	mu   sync.Mutex
	seq  uint64
	subs map[chan Event]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[chan Event]struct{}{}} }

func (h *Hub) Publish(topic Topic) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	event := Event{Seq: h.seq, Topic: topic}
	for ch := range h.subs {
		select {
		case ch <- event:
		default:
			delete(h.subs, ch)
			close(ch)
		}
	}
}

// Subscribe returns the events published after the call and a cancel that
// must be called once. The channel closes if the subscriber falls behind.
func (h *Hub) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, subscriberBuffer)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
	}
}
