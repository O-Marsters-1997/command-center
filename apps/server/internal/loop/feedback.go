package loop

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) applyFeedback(
	ctx context.Context, snap derive.Snapshot, t *tick, byURL map[derive.TicketURL]reconcile.Ticket,
) error {
	for _, f := range snap.Feedback() {
		ticket, ok := byURL[f.Ticket]
		entry, found := snap.Entry(f.Ticket)
		if !ok || !found || slices.Contains(t.spawned, f.Ticket) {
			continue
		}
		if err := l.feedbackOne(ctx, snap, t, ticket, entry, f); err != nil && !errors.Is(err, errIntentPending) {
			return fmt.Errorf("%s/%s: %w", ticket.Repo, ticket.Branch, err)
		}
	}
	return nil
}

func (l *Loop) feedbackOne(
	ctx context.Context, snap derive.Snapshot, t *tick, ticket reconcile.Ticket, entry derive.Entry, f derive.Feedback,
) error {
	worktree, refusal := idleWorktreeFor(ticket.Plan(), t.obs)
	if refusal != "" {
		return nil
	}
	if !snap.SlotFree(false, t.started()) {
		return errIntentPending
	}
	begin, err := l.startOf(ctx, t, entry)
	if err != nil {
		return err
	}
	in := reconcile.Input{Kind: f.Kind, Key: f.Key}
	switch f.Kind {
	case reconcile.InputCILog:
		logs, err := l.failedLogs(ctx, ticket, entry, t.obs)
		if err != nil {
			return err
		}
		in.CILog = option.Some(strings.TrimSpace(logs))
	case reconcile.InputConflict:
		at, ok := snap.Conflict(f.Ticket).Get()
		if !ok {
			return nil
		}
		paths, err := git.ConflictedPaths(ctx, worktree)
		if err != nil {
			return fmt.Errorf("read conflicts in %s: %w", worktree, err)
		}
		if len(paths) == 0 {
			return nil
		}
		in.Conflict = option.Some(reconcile.Conflict{Paths: paths, BranchTip: at.BranchTip, BaseTip: at.BaseTip})
	case reconcile.InputNone, reconcile.InputMessage, reconcile.InputReviewComments:
		return nil
	}
	next := begin.workflow.Next(t.input.Passes[f.Ticket], in)
	if next.Kind != reconcile.NextRun || next.Input.Kind != f.Kind {
		return nil
	}
	_, err = l.spawnNext(ctx, t, ticket, entry, begin.workflow, next, worktree, func(spec *spawnSpec) {
		spec.cause = f.Cause
	})
	if err != nil {
		return fmt.Errorf("spawn %s run: %w", f.Kind, err)
	}
	return nil
}

func (l *Loop) spawnNext(
	ctx context.Context, t *tick, ticket reconcile.Ticket, entry derive.Entry, w reconcile.Workflow,
	next reconcile.Next, worktree string, adjust func(*spawnSpec),
) (derive.RunID, error) {
	baseline, err := l.baseline(ctx, ticket)
	if err != nil {
		return 0, err
	}
	pass := l.withHandoffs(w.Pass(t.input.Passes[derive.TicketURL(ticket.URL)]))
	step := next.Step.Unwrap()
	begin := start{workflow: w, step: step, verify: t.obs.Settings[ticket.Repo].VerifyCommand, input: next.Input}
	spec := begin.spec(ticket, entry.Ticket, worktree, baseline, entry.PromptHash, pass)
	spec.kind = derive.RunKindFollowUp
	spec.message = next.Input.Message
	section := next.Input.Section()
	spec.prompt = strings.TrimSpace(reconcile.ComposeStep(entry.Ticket, step, pass)) + "\n\n" + section
	if session := next.Resume.UnwrapOr(""); session != "" && l.harness.Resumable(session) {
		spec.resumeSessionID = session
		spec.prompt = section
	}
	if adjust != nil {
		adjust(&spec)
	}
	return l.spawnRun(ctx, t, spec)
}

func (l *Loop) withHandoffs(pass []reconcile.StepRun) []reconcile.StepRun {
	pass = slices.Clone(pass)
	for i := range pass {
		if handoff := l.readHandoff(pass[i].ID); handoff.IsSome() {
			pass[i].Evidence.Handoff = handoff
		}
	}
	return pass
}
