package loop_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/meter"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/meter/metertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/memorytest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream/streamtest"
)

type sampleFixture struct {
	store  *storepkg.Store
	memory *memorytest.Recorder
	at     time.Time
}

func newSampleFixture(t *testing.T) *sampleFixture {
	t.Helper()
	return &sampleFixture{
		store: cctest.Store(t), memory: &memorytest.Recorder{}, at: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC),
	}
}

func (f *sampleFixture) liveRun(t *testing.T, pgid int) int64 {
	t.Helper()
	ctx := t.Context()
	tickets := []storepkg.Ticket{{URL: "sandbox://CC-1", Repo: "repo", Branch: "cc-1"}}
	if err := f.store.UpsertTickets(ctx, tickets); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	id, _, err := f.store.InsertSessionRunSkeleton(ctx, storepkg.RunSkeleton{
		Ticket:   "sandbox://CC-1",
		Kind:     derive.RunKindAgent,
		Step:     "implement",
		Workflow: reconcile.WorkflowRef{Name: "v0", Revision: 1},
	})
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	if err := f.store.RecordSpawn(ctx, storepkg.Spawn{RunID: derive.RunID(id), Pgid: pgid, StartedAt: f.at}); err != nil {
		t.Fatalf("RecordSpawn: %v", err)
	}
	return int64(id)
}

func (f *sampleFixture) sampler(m meter.Meter, clock loop.Clock) *loop.Sampler {
	return &loop.Sampler{
		Logger: slog.New(slog.DiscardHandler), Memory: f.memory, Meter: m, Clock: clock,
		Reconcile: reconcile.New(f.store, nil, config.Config{}, reconciletest.BuiltinSource()),
	}
}

func TestSampler_SampleOnce(t *testing.T) {
	t.Parallel()

	t.Run("a live run's processes are recorded against it and others' are dropped", func(t *testing.T) {
		t.Parallel()
		f := newSampleFixture(t)
		runID := f.liveRun(t, 4242)
		m := metertest.Meter{Total: 32 << 30, Used: 8 << 30, Procs: []meter.Process{
			{Pgid: 4242, Pid: 4242, Name: "claude", Args: "claude --print", RSS: 500 << 20},
			{Pgid: 4242, Pid: 4243, Name: "gopls", Args: "gopls serve", RSS: 700 << 20},
			{Pgid: 9, Pid: 9, Name: "other", Args: "other", RSS: 1 << 20},
		}}

		if err := f.sampler(m, fixedClock(f.at)).SampleOnce(t.Context()); err != nil {
			t.Fatalf("SampleOnce() error = %v", err)
		}

		want := []memory.Sample{{At: f.at, Total: 32 << 30, Used: 8 << 30, Procs: []memory.ProcFact{
			{RunID: runID, Pid: 4242, Name: "claude", Args: "claude --print", RSS: 500 << 20},
			{RunID: runID, Pid: 4243, Name: "gopls", Args: "gopls serve", RSS: 700 << 20},
		}}}
		if diff := cmp.Diff(want, f.memory.Samples()); diff != "" {
			t.Errorf("recorded samples (-want +got):\n%s", diff)
		}
	})

	t.Run("a reading publishes memory", func(t *testing.T) {
		t.Parallel()
		f := newSampleFixture(t)
		published := &streamtest.Fake{}
		s := f.sampler(metertest.Meter{Total: 1}, fixedClock(f.at))
		s.Publisher = published

		if err := s.SampleOnce(t.Context()); err != nil {
			t.Fatalf("SampleOnce() error = %v", err)
		}

		if diff := cmp.Diff([]stream.Topic{stream.Memory}, published.Topics()); diff != "" {
			t.Errorf("topics published by one sample (-want +got):\n%s", diff)
		}
	})

	t.Run("no live run still records a sample without processes", func(t *testing.T) {
		t.Parallel()
		f := newSampleFixture(t)

		if err := f.sampler(metertest.Meter{Total: 1, Used: 0}, fixedClock(f.at)).SampleOnce(t.Context()); err != nil {
			t.Fatalf("SampleOnce() error = %v", err)
		}

		want := []memory.Sample{{At: f.at, Total: 1}}
		if diff := cmp.Diff(want, f.memory.Samples()); diff != "" {
			t.Errorf("recorded samples (-want +got):\n%s", diff)
		}
	})
}

type flakyMeter struct {
	calls  int
	cancel context.CancelFunc
}

func (m *flakyMeter) Read(context.Context, []int) (meter.Reading, error) {
	m.calls++
	switch m.calls {
	case 1:
		return meter.Reading{}, errors.New("ps unavailable")
	case 2:
		return meter.Reading{Total: 1, Used: 1}, nil
	}
	m.cancel()
	return meter.Reading{}, errors.New("stop")
}

type tickClock struct {
	at    time.Time
	ticks chan time.Time
}

func (c tickClock) Now() time.Time                       { return c.at }
func (c tickClock) After(time.Duration) <-chan time.Time { return c.ticks }

func TestSampler_Run(t *testing.T) {
	t.Parallel()
	f := newSampleFixture(t)
	clock := tickClock{at: f.at, ticks: make(chan time.Time)}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- f.sampler(&flakyMeter{cancel: cancel}, clock).Run(ctx) }()

	clock.ticks <- f.at
	clock.ticks <- f.at
	if err := <-done; err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := len(f.memory.Samples()); got != 1 {
		t.Errorf("samples after a failed read, a good one and a cancelled one = %d, want 1", got)
	}
}
