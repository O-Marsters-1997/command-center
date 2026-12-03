package loop

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/workflow"
)

func (l *Loop) applyResolveIntents(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]store.Ticket,
) error {
	return l.eachIntentEntry(ctx, snap, derive.VerbResolve, func(_ derive.Intent, e derive.Entry) (handled, error) {
		ticket, ok := byURL[e.Ticket.URL]
		if !ok {
			return failedWith(untrackedTicket), nil
		}
		return l.resolveOne(ctx, snap, t, ticket, byURL)
	})
}

func (l *Loop) resolveOne(
	ctx context.Context, snap derive.Snapshot, t *tick, ticket store.Ticket, byURL map[derive.TicketURL]store.Ticket,
) (handled, error) {
	url := derive.TicketURL(ticket.URL)
	refuse := func(reason string) (handled, error) {
		return l.refuse(ctx, ticket.URL, store.EventResolveRefused, reason)
	}

	if !snap.Offers(url, derive.VerbResolve) {
		return refuse("the ticket is not refresh conflicted")
	}
	conflict := snap.Conflict(url)
	if conflict.IsNone() {
		return refuse("no conflict is recorded for this ticket")
	}
	at := conflict.Unwrap()
	worktreePath, refusal := idleWorktreeFor(ticket.Plan(), t.obs)
	if refusal != "" {
		return refuse(refusal)
	}
	pair := fmt.Sprintf("%s %s", at.BranchTip, at.BaseTip)
	paths, err := git.ConflictedPaths(ctx, worktreePath)
	if err != nil {
		return handled{}, fmt.Errorf("read conflicts in %s: %w", worktreePath, err)
	}
	if len(paths) == 0 {
		return refuse(fmt.Sprintf("no conflicted paths in %s", worktreePath))
	}

	entry, _ := snap.Entry(url)
	base := entry.Unlock.BaseBranch
	brief := workflow.ResolveBrief{
		Title: ticket.Title, BaseTitle: base, BaseBranch: base, At: at, Paths: paths,
	}
	for _, peer := range byURL {
		if peer.Repo == ticket.Repo && peer.Branch == base {
			brief.BaseTitle = peer.Title
			break
		}
	}

	if !snap.SlotFree(false, t.started()) {
		return handled{}, errIntentPending
	}
	baseline, err := l.baseline(ctx, ticket)
	if err != nil {
		return handled{}, err
	}
	if err := l.event(ctx, ticket.URL, store.EventResolveStarted, pair); err != nil {
		return handled{}, err
	}
	runID, err := l.spawnRun(ctx, t, spawnSpec{
		ticket: ticket, worktree: worktreePath, baseline: baseline,
		kind: derive.RunKindResolve, prompt: workflow.ComposeResolve(brief), choice: entry.Ticket.Choice,
	})
	if err != nil {
		return handled{}, fmt.Errorf("spawn resolve in %s: %w", worktreePath, err)
	}
	return spawned(runID), nil
}
