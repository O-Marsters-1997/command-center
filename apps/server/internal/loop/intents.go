package loop

import (
	"context"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type handled struct {
	outcome derive.IntentOutcome
	detail  string
	run     option.Option[derive.RunID]
}

const untrackedTicket = "the ticket is not tracked"

var succeeded = handled{outcome: derive.IntentDone}

func failedWith(detail string) handled {
	return handled{outcome: derive.IntentFailed, detail: detail}
}

func spawned(id derive.RunID) handled {
	return handled{run: option.Some(id)}
}

func (l *Loop) refuse(ctx context.Context, url string, kind reconcile.EventKind, detail string) (handled, error) {
	return failedWith(detail), l.event(ctx, url, kind, detail)
}

type snapshotKey struct{}

func withSnapshot(ctx context.Context, snap derive.Snapshot) context.Context {
	return context.WithValue(ctx, snapshotKey{}, snap)
}

func ticketState(ctx context.Context, url derive.TicketURL) derive.State {
	snap, ok := ctx.Value(snapshotKey{}).(derive.Snapshot)
	if !ok {
		return derive.StateUnknown
	}
	entry, ok := snap.Entry(url)
	if !ok {
		return derive.StateUnknown
	}
	return entry.State
}
