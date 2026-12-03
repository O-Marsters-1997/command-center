package streamtest

import (
	"sync"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

// Fake records every topic published to it, in order.
type Fake struct {
	mu     sync.Mutex
	topics []stream.Topic
}

func (f *Fake) Publish(topic stream.Topic) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.topics = append(f.topics, topic)
}

func (f *Fake) Topics() []stream.Topic {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]stream.Topic(nil), f.topics...)
}
