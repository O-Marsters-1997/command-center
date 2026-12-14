package published

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

type Frame struct {
	Seq   uint64
	Frame reconcile.Frame
}

type Events interface {
	AppendEvent(ctx context.Context, e reconcile.Event) error
	Absorb(ctx context.Context, a reconcile.Absorption) error
}

type Notifier interface {
	Notify(ctx context.Context, title, body string) error
}

type Board struct {
	pub      stream.Publisher
	seq      atomic.Uint64
	latest   atomic.Pointer[Frame]
	events   Events
	notifier Notifier
	logger   *slog.Logger
	mu       sync.Mutex
	changed  chan struct{}
}

func New(pub stream.Publisher) *Board { return &Board{pub: pub, changed: make(chan struct{})} }

func (b *Board) Record(events Events, notifier Notifier, logger *slog.Logger) *Board {
	b.events, b.notifier, b.logger = events, notifier, logger
	return b
}

func (b *Board) Publish(ctx context.Context, f reconcile.Frame) error {
	if b.events != nil {
		if err := b.recordTransitions(ctx, f.Snapshot); err != nil {
			return fmt.Errorf("record transitions: %w", err)
		}
	}
	b.mu.Lock()
	b.latest.Store(&Frame{Seq: b.seq.Add(1), Frame: f})
	close(b.changed)
	b.changed = make(chan struct{})
	b.mu.Unlock()
	b.pub.Publish(stream.Tick)
	return nil
}

func (b *Board) Wait(ctx context.Context, after uint64) *Frame {
	for {
		b.mu.Lock()
		changed := b.changed
		b.mu.Unlock()
		if f := b.latest.Load(); f != nil && f.Seq != after {
			return f
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return b.latest.Load()
		}
	}
}

func (b *Board) Seq() uint64 { return b.seq.Load() }

func (b *Board) Latest() (Frame, bool) {
	f := b.latest.Load()
	if f == nil {
		return Frame{}, false
	}
	return *f, true
}

var transitionEvents = map[derive.TransitionKind]reconcile.EventKind{
	derive.TransitionOpened:       reconcile.EventPROpened,
	derive.TransitionMerged:       reconcile.EventPRMerged,
	derive.TransitionChecksLanded: reconcile.EventChecksLanded,
	derive.TransitionVerdict:      reconcile.EventVerdictTransition,
	derive.TransitionParked:       reconcile.EventParked,
	derive.TransitionStage:        reconcile.EventStageEntered,
	derive.TransitionState:        reconcile.EventStateEntered,
}

func (b *Board) recordTransitions(ctx context.Context, snap derive.Snapshot) error {
	verdictChanged := false
	for _, tr := range snap.Transitions() {
		kind, ok := transitionEvents[tr.Kind]
		if !ok {
			return fmt.Errorf("transition kind %q has no event", tr.Kind)
		}
		ev := reconcile.Event{At: tr.At, TicketURL: string(tr.Ticket), Kind: kind, Detail: tr.Detail}
		if err := b.events.AppendEvent(ctx, ev); err != nil {
			return fmt.Errorf("record %s for %s: %w", kind, tr.Ticket, err)
		}
		verdictChanged = verdictChanged || tr.Kind == derive.TransitionVerdict
		if tr.Kind == derive.TransitionParked {
			if err := b.notifier.Notify(ctx, "Ticket parked", string(tr.Ticket)+": "+tr.Detail); err != nil {
				b.logger.Warn("notify parked ticket", "ticket", tr.Ticket, "err", err)
			}
		}
	}
	if !verdictChanged {
		return nil
	}
	saved := make(map[string]string, len(snap.Verdicts()))
	for url, v := range snap.Verdicts() {
		saved[string(url)] = v
	}
	if err := b.events.Absorb(ctx, reconcile.Absorption{Verdicts: saved}); err != nil {
		return fmt.Errorf("absorb verdicts: %w", err)
	}
	return nil
}
