package memorytest

import (
	"context"
	"sync"
	"time"

	memory "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
)

type Recorder struct {
	mu      sync.Mutex
	samples []memory.Sample
	prunes  []time.Time
}

func (r *Recorder) RecordSample(_ context.Context, s memory.Sample) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.samples = append(r.samples, s)
	return nil
}

func (r *Recorder) Prune(_ context.Context, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.prunes = append(r.prunes, now)
	return nil
}

func (r *Recorder) Samples() []memory.Sample {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]memory.Sample(nil), r.samples...)
}

func (r *Recorder) Prunes() []time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Time(nil), r.prunes...)
}
