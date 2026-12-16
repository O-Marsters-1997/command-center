package loop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) feedRedCI(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]reconcile.Ticket,
) error {
	for _, red := range snap.AutoFollowUps() {
		ticket, ok := byURL[red.Ticket]
		if !ok {
			continue
		}
		if _, refusal := idleWorktreeFor(ticket.Plan(), t.obs); refusal != "" {
			continue
		}
		in := reconcile.Input{Kind: reconcile.InputCILog, Key: string(red.Tip)}
		_, err := l.followUpOne(ctx, snap, t, ticket, reconcile.FollowUpPayload{}, in, red.Cause,
			func(entry derive.Entry) (string, error) { return l.failureLog(ctx, ticket, entry, red, t.obs) })
		if err != nil && !errors.Is(err, errIntentPending) {
			return fmt.Errorf("%s/%s: %w", ticket.Repo, ticket.Branch, err)
		}
	}
	return nil
}

func (l *Loop) failureLog(
	ctx context.Context, ticket reconcile.Ticket, entry derive.Entry, red derive.AutoFollowUp, obs derive.Observation,
) (string, error) {
	if red.Cause == derive.CauseVerifyFailed {
		return l.tailOf(red.LogPath), nil
	}
	logs, err := l.failedLogs(ctx, ticket, entry, obs)
	return strings.TrimSpace(logs), err
}
