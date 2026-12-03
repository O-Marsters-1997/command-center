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

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

const maxCommandHandoffBytes = 4000

type start struct {
	workflow reconcile.Workflow
	step     reconcile.Step
	verify   []string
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
	if spec.step.Prompt == "" || spec.step.Command {
		return l.ws.SystemPromptPath, nil
	}
	path := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.system.md", runID))
	if err := os.WriteFile(path, []byte(agentSystemPrompt+"\n"+spec.step.Prompt), 0o600); err != nil {
		return "", fmt.Errorf("write system prompt for run %d: %w", runID, err)
	}
	return path, nil
}

func (l *Loop) workflowByHash(hash string) (reconcile.Workflow, bool) {
	if hash == "" {
		return reconcile.Workflow{}, false
	}
	for _, w := range l.workflows {
		if w.Hash == hash {
			return w, true
		}
	}
	return reconcile.Workflow{}, false
}

func (l *Loop) stepOf(run reconcile.PendingRun) (reconcile.Workflow, reconcile.Step, bool) {
	w, ok := l.workflowByHash(run.WorkflowHash)
	if !ok {
		return reconcile.Workflow{}, reconcile.Step{}, false
	}
	i := slices.IndexFunc(w.Steps, func(s reconcile.Step) bool { return s.Name == run.Step })
	if i < 0 {
		return reconcile.Workflow{}, reconcile.Step{}, false
	}
	return w, w.Steps[i], true
}

func finalStep(w reconcile.Workflow, s reconcile.Step) bool {
	return w.Steps[len(w.Steps)-1].Name == s.Name
}

func (l *Loop) startOf(entry derive.Entry, obs derive.Observation) start {
	w, ok := l.workflows[entry.Workflow]
	if !ok {
		w = l.workflows[config.DefaultWorkflow]
	}
	verify := obs.Settings[entry.Ticket.Repo].VerifyCommand
	return start{workflow: w, step: w.First(len(verify) > 0).UnwrapOr(w.Steps[0]), verify: verify}
}

func stepPrompt(ticket reconcile.Ticket, launched derive.Ticket, step reconcile.Step, pass []reconcile.StepRun) string {
	if step.Prompt == "" {
		return agentPrompt(ticket, launched)
	}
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
	latest, err := l.reconcile.LatestRunsByTicket(ctx)
	if err != nil {
		return fmt.Errorf("latest runs: %w", err)
	}
	summary := latest[url]
	w, ok := l.workflowByHash(summary.WorkflowHash)
	if !ok {
		return nil
	}
	worktree, ok := t.obs.Worktrees[ticket.Ref()]
	if !ok {
		return l.event(ctx, ticket.URL, reconcile.EventSpawnFailed, "no worktree to continue the workflow in")
	}
	verify := t.obs.Settings[ticket.Repo].VerifyCommand
	passes, err := l.reconcile.PassRuns(ctx)
	if err != nil {
		return fmt.Errorf("pass runs: %w", err)
	}
	pass := w.Pass(passes[url], len(verify) > 0)
	for i := range pass {
		pass[i].Handoff = l.readHandoff(pass[i].ID)
	}
	baseline, err := l.baseline(ctx, ticket)
	if err != nil {
		return err
	}
	begin := start{workflow: w, step: entry.Next.Step.Unwrap(), verify: verify}
	_, err = l.spawnRun(ctx, t, begin.spec(ticket, entry.Ticket, worktree, baseline, summary.PromptHash, pass))
	return err
}

func (l *Loop) passBaseline(
	ctx context.Context, w reconcile.Workflow, run reconcile.PendingRun, hasVerify bool,
) (string, error) {
	passes, err := l.reconcile.PassRuns(ctx)
	if err != nil {
		return "", fmt.Errorf("pass runs: %w", err)
	}
	pass := w.Pass(passes[derive.TicketURL(run.TicketID)], hasVerify)
	if len(pass) == 0 {
		return run.BaselineSHA, nil
	}
	baseline, err := l.reconcile.RunBaseline(ctx, pass[0].ID)
	if err != nil {
		return "", fmt.Errorf("pass baseline: %w", err)
	}
	return baseline, nil
}

func (l *Loop) writeHandoff(
	run reconcile.PendingRun, step reconcile.Step, lastMessage option.Option[string], failed bool,
) {
	var body string
	switch {
	case step.Writes:
		body = lastMessage.UnwrapOr("")
	case step.Command && failed:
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

func (l *Loop) prBody(ctx context.Context, url derive.TicketURL, stacked string) string {
	latest, err := l.reconcile.LatestRunsByTicket(ctx)
	if err != nil {
		l.logger.Warn("read latest run for pr body", "ticket", url, "err", err)
		return stacked
	}
	handoff := strings.TrimSpace(l.readHandoff(latest[url].ID).UnwrapOr(""))
	switch {
	case handoff == "":
		return stacked
	case stacked == "":
		return handoff
	default:
		return stacked + "\n\n" + handoff
	}
}
