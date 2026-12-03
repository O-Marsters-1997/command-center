package loop

import (
	"context"
	"errors"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/workflow"
)

func (l *Loop) applyAutoFollowUps(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]store.Ticket,
) error {
	for _, auto := range snap.AutoFollowUps() {
		ticket, ok := byURL[auto.Ticket]
		entry, found := snap.Entry(auto.Ticket)
		if !ok || !found {
			continue
		}
		if _, refusal := idleWorktreeFor(ticket.Plan(), t.obs); refusal != "" {
			continue
		}
		picked := store.FollowUpPayload{Message: l.autoMessage(auto, entry, t.obs.PRs[ticket.Ref()].Checks)}
		_, err := l.followUpOne(ctx, snap, t, ticket, picked, auto.Cause)
		if err != nil && !errors.Is(err, errIntentPending) {
			return fmt.Errorf("%s/%s: %w", ticket.Repo, ticket.Branch, err)
		}
	}
	return nil
}

func (l *Loop) autoMessage(auto derive.AutoFollowUp, entry derive.Entry, checks map[string]derive.CheckState) string {
	if auto.Cause == derive.CauseVerifyFailed {
		return workflow.ComposeFixVerify(l.tailOf(auto.LogPath))
	}
	return workflow.ComposeFixCI(entry.RedChecks(checks))
}

func (l *Loop) rerunFailedChecks(ctx context.Context, snap derive.Snapshot, byURL map[derive.TicketURL]store.Ticket) {
	reran := map[string]bool{}
	for _, r := range snap.Reruns() {
		id, err := gh.RunID(r.DetailsURL)
		if err != nil || reran[id] {
			continue
		}
		reran[id] = true
		if err := l.forge.Rerun(ctx, l.checkout(byURL[r.Ticket].Repo), r.DetailsURL); err != nil {
			l.logger.Warn("rerun failed check", "ticket", r.Ticket, "err", err)
		}
	}
}
