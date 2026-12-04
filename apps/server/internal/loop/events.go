package loop

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time                         { return time.Now() }
func (RealClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

func (l *Loop) applyDraftGate(ctx context.Context, snap derive.Snapshot) error {
	return eachEntry(snap, func(e derive.Entry) bool { return e.ReadyToUndraft }, func(e derive.Entry) error {
		t := e.Ticket
		if err := l.forge.Ready(ctx, l.checkout(t.Repo), t.Branch); err != nil {
			return l.event(ctx, string(t.URL), reconcile.EventDraftReadyFailed, err.Error())
		}
		return l.event(ctx, string(t.URL), reconcile.EventDraftReady, "")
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
		return l.event(ctx, url, reconcile.EventRetargetFailed, err.Error())
	}

	err := l.reconcile.RecordPush(ctx, reconcile.Push{
		Ticket: t.URL, Tip: row.PushedTip, BaseSHA: row.BaseSHAAtPush, BaseBranch: derive.DefaultBaseBranch,
		At: l.clock.Now(),
	})
	if err != nil {
		return fmt.Errorf("record retargeted push: %w", err)
	}
	detail := fmt.Sprintf("re-pointed %s from %s at %s, which merged", t.Branch, row.BaseBranch, derive.DefaultBaseBranch)
	if err := l.event(ctx, url, reconcile.EventRetargeted, detail); err != nil {
		return fmt.Errorf("record retarget: %w", err)
	}
	if _, err := l.refreshOne(ctx, snap, obs, t, row, false); err != nil {
		return fmt.Errorf("refresh after retarget: %w", err)
	}
	return nil
}
