package loop

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
)

type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time                         { return time.Now() }
func (RealClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

var transitionEvents = map[derive.TransitionKind]store.EventKind{
	derive.TransitionOpened:       store.EventPROpened,
	derive.TransitionMerged:       store.EventPRMerged,
	derive.TransitionChecksLanded: store.EventChecksLanded,
	derive.TransitionVerdict:      store.EventVerdictTransition,
	derive.TransitionParked:       store.EventParked,
	derive.TransitionStage:        store.EventStageEntered,
}

func (l *Loop) recordTransitions(ctx context.Context, snap derive.Snapshot) error {
	verdictChanged := false
	for _, tr := range snap.Transitions() {
		kind, ok := transitionEvents[tr.Kind]
		if !ok {
			return fmt.Errorf("transition kind %q has no event", tr.Kind)
		}
		ev := store.Event{At: tr.At, TicketURL: string(tr.Ticket), Kind: kind, Detail: tr.Detail}
		if err := l.reconcile.AppendEvent(ctx, ev); err != nil {
			return fmt.Errorf("record %s for %s: %w", kind, tr.Ticket, err)
		}
		verdictChanged = verdictChanged || tr.Kind == derive.TransitionVerdict
		if tr.Kind == derive.TransitionParked && l.notifier != nil {
			if err := l.notifier.Notify(ctx, "Ticket parked", string(tr.Ticket)+": "+tr.Detail); err != nil {
				l.logger.Warn("notify parked ticket", "ticket", tr.Ticket, "err", err)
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
	if err := l.reconcile.Absorb(ctx, reconcile.Absorption{Verdicts: saved}); err != nil {
		return fmt.Errorf("absorb verdicts: %w", err)
	}
	return nil
}

func (l *Loop) applyDraftGate(ctx context.Context, snap derive.Snapshot) error {
	return eachEntry(snap, func(e derive.Entry) bool { return e.ReadyToUndraft }, func(e derive.Entry) error {
		t := e.Ticket
		if err := l.forge.Ready(ctx, l.checkout(t.Repo), t.Branch); err != nil {
			return l.event(ctx, string(t.URL), store.EventDraftReadyFailed, err.Error())
		}
		return l.event(ctx, string(t.URL), store.EventDraftReady, "")
	})
}

// Mergify's queue takes main-based pull requests only, and both repos delete a merged branch.
func (l *Loop) retargetMerged(ctx context.Context, snap derive.Snapshot, obs derive.Observation) error {
	for _, r := range snap.Retargets() {
		e, _ := snap.Entry(r.Ticket)
		if err := l.retargetOne(ctx, snap, obs, e.Ticket, r.Row); err != nil {
			return fmt.Errorf("%s/%s: %w", e.Ticket.Repo, e.Ticket.Branch, err)
		}
	}
	return nil
}

func (l *Loop) retargetOne(
	ctx context.Context, snap derive.Snapshot, obs derive.Observation, t derive.Ticket, row derive.PushRow,
) error {
	url := string(t.URL)
	repoPath := l.checkout(t.Repo)
	if err := l.forge.Edit(ctx, repoPath, t.Branch, derive.DefaultBaseBranch); err != nil {
		return l.event(ctx, url, store.EventRetargetFailed, err.Error())
	}

	err := l.reconcile.RecordPush(ctx, store.Push{
		Ticket: t.URL, Tip: row.PushedTip, BaseSHA: row.BaseSHAAtPush, BaseBranch: derive.DefaultBaseBranch,
		At: l.clock.Now(),
	})
	if err != nil {
		return fmt.Errorf("record retargeted push: %w", err)
	}
	detail := fmt.Sprintf("re-pointed %s from %s at %s, which merged", t.Branch, row.BaseBranch, derive.DefaultBaseBranch)
	if err := l.event(ctx, url, store.EventRetargeted, detail); err != nil {
		return fmt.Errorf("record retarget: %w", err)
	}
	if _, err := l.refreshOne(ctx, snap, obs, t, row, false); err != nil {
		return fmt.Errorf("refresh after retarget: %w", err)
	}
	return nil
}
