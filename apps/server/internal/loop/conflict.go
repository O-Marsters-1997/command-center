package loop

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) applyConflicts(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]reconcile.Ticket,
) error {
	for _, e := range snap.Entries {
		at, ok := snap.Conflict(e.Ticket.URL).Get()
		ticket, tracked := byURL[e.Ticket.URL]
		if !ok || !tracked || !t.obs.MidMerge[ticket.Ref()] {
			continue
		}
		if err := l.conflictOne(ctx, snap, t, ticket, e, at); err != nil && !errors.Is(err, errIntentPending) {
			return fmt.Errorf("%s/%s: %w", ticket.Repo, ticket.Branch, err)
		}
	}
	return nil
}

func (l *Loop) conflictOne(
	ctx context.Context, snap derive.Snapshot, t *tick, ticket reconcile.Ticket, entry derive.Entry, at derive.ConflictAt,
) error {
	worktreePath, refusal := idleWorktreeFor(ticket.Plan(), t.obs)
	if refusal != "" || !snap.SlotFree(false, t.started()) {
		return nil
	}
	paths, err := git.ConflictedPaths(ctx, worktreePath)
	if err != nil {
		return fmt.Errorf("read conflicts in %s: %w", worktreePath, err)
	}
	if len(paths) == 0 {
		return nil
	}
	begin, err := l.startOf(ctx, t, entry)
	if err != nil {
		return err
	}
	in := reconcile.Input{
		Kind: reconcile.InputConflict,
		Key:  fmt.Sprintf("%s %s", at.BranchTip, at.BaseTip),
		Conflict: option.Some(reconcile.Conflict{
			Paths: paths, BranchTip: at.BranchTip, BaseTip: at.BaseTip,
		}),
	}
	url := derive.TicketURL(ticket.URL)
	next := derive.NextFor(begin.workflow, t.input.Passes[url], in)
	if next.Kind != reconcile.NextRun || next.Input.Kind != reconcile.InputConflict {
		return nil
	}
	_, err = l.spawnNext(ctx, t, ticket, entry, begin.workflow, next, worktreePath, func(spec *spawnSpec) {
		spec.choice = entry.Ticket.Choice
	})
	if err != nil {
		return fmt.Errorf("spawn conflict run: %w", err)
	}
	if slices.Contains(t.spawned, url) {
		t.obs.MarkAlive(url)
	}
	return nil
}
