package loop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

const maxCommandHandoffBytes = 4000

type start struct {
	workflow reconcile.Workflow
	step     reconcile.Step
	command  []string
	input    reconcile.Input
	launchID int64
	round    int
	cause    reconcile.Cause
}

func (l *Loop) handoffPath(id derive.RunID) string {
	return filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.handoff.md", id))
}

func (l *Loop) readHandoff(id derive.RunID) option.Option[string] {
	data, err := os.ReadFile(l.handoffPath(id))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			l.logger.Warn("read handoff", "run", id, "err", err)
		}
		return option.None[string]()
	}
	return option.Some(string(data))
}

func (l *Loop) systemPromptFor(runID int64, spec spawnSpec) (string, error) {
	if spec.step.Prompt == "" || spec.step.Command != reconcile.CommandNone {
		return l.ws.SystemPromptPath, nil
	}
	path := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.system.md", runID))
	prompt := agentSystemPrompt + "\n" + spec.step.Prompt + verdictInstruction(spec.step)
	if err := os.WriteFile(path, []byte(prompt), 0o600); err != nil {
		return "", fmt.Errorf("write system prompt for run %d: %w", runID, err)
	}
	return path, nil
}

func verdictInstruction(step reconcile.Step) string {
	if len(step.Routes) == 0 {
		return ""
	}
	names := make([]string, len(step.Routes))
	for i, r := range step.Routes {
		names[i] = string(r.Verdict)
	}
	return "\n\n## Verdict\n\nEnd your last message with the line `VERDICT: <name>`, " +
		"where <name> is one of: " + strings.Join(names, ", ") + "."
}

func stepOf(in derive.Input, run reconcile.PendingRun) (reconcile.Workflow, reconcile.Step, bool) {
	w, ok := in.Workflows[run.Workflow]
	if !ok {
		return reconcile.Workflow{}, reconcile.Step{}, false
	}
	i := slices.IndexFunc(w.Steps, func(s reconcile.Step) bool { return s.Name == run.Step })
	if i < 0 {
		return reconcile.Workflow{}, reconcile.Step{}, false
	}
	return w, w.Steps[i], true
}

func (l *Loop) recordStepQueued(ctx context.Context, spec spawnSpec) error {
	if spec.launchID == 0 {
		return nil
	}
	url := spec.ticket.URL
	if spec.input.Kind != reconcile.InputNone {
		detail, err := reconcile.InputReceivedPayload{Kind: string(spec.input.Kind), Key: spec.input.Key}.Encode()
		if err != nil {
			return fmt.Errorf("encode input received payload: %w", err)
		}
		if err := l.event(ctx, url, reconcile.EventInputReceived, detail); err != nil {
			return err
		}
	}
	detail, err := reconcile.StepQueuedPayload{
		Workflow: spec.workflow.Ref.Name, Revision: spec.workflow.Ref.Revision,
		Step: string(spec.step.Name), Round: spec.round, InputKey: spec.input.Key, Cause: spec.cause,
	}.Encode()
	if err != nil {
		return fmt.Errorf("encode step queued payload: %w", err)
	}
	if err := l.event(ctx, url, reconcile.EventStepQueued, detail); err != nil {
		return fmt.Errorf("record step queued for %s: %w", url, err)
	}
	return nil
}

func (l *Loop) recordFactoryOutcome(
	ctx context.Context, in derive.Input, w reconcile.Workflow, run reconcile.PendingRun, evidence reconcile.StepEvidence,
) error {
	url := derive.TicketURL(run.TicketID)
	history := append(slices.Clone(in.Passes[url]), reconcile.StepRun{
		ID: derive.RunID(run.ID), Step: run.Step, Evidence: evidence,
	})
	var kind reconcile.EventKind
	var detail string
	var err error
	switch next := derive.NextFor(w, history, reconcile.Input{}); next.Kind {
	case reconcile.NextDone:
		kind = reconcile.EventFactoryDone
		detail, err = reconcile.FactoryDonePayload{
			Workflow: w.Ref.Name, Revision: w.Ref.Revision, PRFromStep: next.PR.IsSome(),
		}.Encode()
	case reconcile.NextPark:
		kind = reconcile.EventFactoryParked
		detail, err = reconcile.FactoryParkedPayload{
			Workflow: w.Ref.Name, Revision: w.Ref.Revision, Reason: string(next.Reason),
		}.Encode()
	case reconcile.NextRun:
		return nil
	}
	if err != nil {
		return fmt.Errorf("encode %s payload: %w", kind, err)
	}
	if err := l.event(ctx, run.TicketID, kind, detail); err != nil {
		return fmt.Errorf("record %s for run %d: %w", kind, run.ID, err)
	}
	return nil
}

func (l *Loop) startOf(ctx context.Context, t *tick, entry derive.Entry) (start, error) {
	w, ok := t.input.Workflows[entry.Workflow]
	if !ok {
		return start{}, fmt.Errorf("launch %d pins workflow %s r%d: %w",
			entry.LaunchID, entry.Workflow.Name, entry.Workflow.Revision, reconcile.ErrUnknownWorkflow)
	}
	command := t.obs.Settings[entry.Ticket.Repo].VerifyCommand
	return start{
		workflow: w, step: w.Steps[0], command: command, launchID: entry.LaunchID,
		cause: derive.NextFor(w, nil, reconcile.Input{}).Cause,
	}, nil
}

func (l *Loop) reRunStart(ctx context.Context, t *tick, ticket reconcile.Ticket, entry derive.Entry) (start, error) {
	tracked, err := l.repos.Repos(ctx)
	if err != nil {
		return start{}, fmt.Errorf("load repos: %w", err)
	}
	subject := factory.Subject{Feature: ticket.Feature, Repo: ticket.Repo}
	if i := slices.IndexFunc(tracked, func(r repos.Repo) bool { return r.Name == ticket.Repo }); i >= 0 {
		subject.Project = tracked[i].Project
	}
	w, err := l.reconcile.ResolveWorkflow(ctx, subject)
	if err != nil {
		return start{}, fmt.Errorf("resolve %s's workflow for re-run: %w", ticket.URL, err)
	}
	command := t.obs.Settings[ticket.Repo].VerifyCommand
	return start{
		workflow: w, step: w.Steps[0], command: command, launchID: entry.LaunchID,
		cause: derive.NextFor(w, nil, reconcile.Input{}).Cause,
	}, nil
}

func stepPrompt(ticket reconcile.Ticket, launched derive.Ticket, step reconcile.Step, pass []reconcile.StepRun) string {
	step.Prompt = ""
	prompt := strings.TrimSpace(reconcile.ComposeStep(launched, step, pass))
	if ticket.Body != "" {
		prompt += "\n\n## Ticket body\n\n" + ticket.Body
	}
	return prompt
}

func (l *Loop) advancePass(
	ctx context.Context, t *tick, ticket reconcile.Ticket, entry derive.Entry,
) error {
	url := derive.TicketURL(ticket.URL)
	summary := t.input.Runs[url]
	w, ok := t.input.Workflows[summary.Workflow]
	if !ok {
		return nil
	}
	worktree, ok := t.obs.Worktrees[ticket.Ref()]
	if !ok {
		return l.event(ctx, ticket.URL, reconcile.EventSpawnFailed, "no worktree to continue the workflow in")
	}
	command := t.obs.Settings[ticket.Repo].VerifyCommand
	pass := l.withHandoffs(w.Pass(t.input.Passes[url]))
	baseline, err := l.baseline(ctx, ticket)
	if err != nil {
		return err
	}
	begin := start{
		workflow: w, step: entry.Next.Step.Unwrap(), command: command, input: entry.Next.Input,
		launchID: entry.LaunchID, round: entry.Next.Round, cause: entry.Next.Cause,
	}
	_, err = l.spawnRun(ctx, t, begin.spec(ticket, entry.Ticket, worktree, baseline, summary.PromptHash, pass))
	return err
}

func passBaseline(in derive.Input, w reconcile.Workflow, run reconcile.PendingRun) string {
	pass := w.Pass(in.Passes[derive.TicketURL(run.TicketID)])
	if len(pass) == 0 {
		return run.BaselineSHA
	}
	return pass[0].Baseline
}

func (l *Loop) writeHandoff(
	run reconcile.PendingRun, step reconcile.Step, lastMessage option.Option[string], failed bool,
) {
	var body string
	switch {
	case step.Writes:
		body = lastMessage.UnwrapOr("")
	case step.Command != reconcile.CommandNone && failed:
		body = "The " + string(step.Name) + " command failed. Its output ended:\n\n" + l.tailOf(run.LogPath)
	}
	if strings.TrimSpace(body) == "" {
		return
	}
	if err := os.WriteFile(l.handoffPath(derive.RunID(run.ID)), []byte(body), 0o600); err != nil {
		l.logger.Warn("write handoff", "run", run.ID, "err", err)
	}
}

func (l *Loop) tailOf(path string) string {
	f, err := os.Open(path)
	if err != nil {
		l.logger.Warn("open command log", "path", path, "err", err)
		return ""
	}
	buf := make([]byte, maxCommandHandoffBytes)
	n := 0
	if info, err := f.Stat(); err != nil {
		l.logger.Warn("stat command log", "path", path, "err", err)
	} else if n, err = f.ReadAt(buf, max(0, info.Size()-maxCommandHandoffBytes)); err != nil && !errors.Is(err, io.EOF) {
		l.logger.Warn("read command log", "path", path, "err", err)
		n = 0
	}
	if err := f.Close(); err != nil {
		l.logger.Warn("close command log", "path", path, "err", err)
	}
	return strings.ToValidUTF8(string(buf[:n]), "")
}

func (l *Loop) pullRequest(
	ctx context.Context, tk *tick, t derive.Ticket, repoPath, base string,
) (delivery.PullRequest, error) {
	if w, ok := tk.input.Workflows[tk.input.Runs[t.URL].Workflow]; ok {
		pass := l.withHandoffs(w.Pass(tk.input.Passes[t.URL]))
		if pr := derive.NextFor(w, pass, reconcile.Input{}).PR; pr.IsSome() {
			return pr.Unwrap(), nil
		}
	}
	subjects, err := git.CommitSubjects(ctx, repoPath, "origin/"+base, t.Branch)
	if err != nil {
		return delivery.PullRequest{}, fmt.Errorf("read commit subjects: %w", err)
	}
	commits := make([]delivery.Commit, len(subjects))
	for i, s := range subjects {
		commits[i] = delivery.Commit{Subject: s}
	}
	title := tk.obs.Titles[t.URL]
	if title == "" {
		title = t.Branch
	}
	return delivery.DefaultPR(title, commits), nil
}

func joinBody(stacked, body string) string {
	return strings.TrimSpace(stacked + "\n\n" + body)
}
