package loop

import (
	"context"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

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
	command := t.obs.Settings[ticket.Repo].VerifyCommand
	begin := start{
		workflow: w, step: step, command: command, input: next.Input, cause: next.Cause, launchID: entry.LaunchID,
	}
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
