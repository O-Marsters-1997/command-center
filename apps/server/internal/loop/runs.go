package loop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) cancelRun(t *tick, ticketURL string, pgid int) error {
	if err := l.runner.Cancel(pgid); err != nil {
		return fmt.Errorf("cancel %s (pgid %d): %w", ticketURL, pgid, err)
	}
	t.cancelled[pgid] = true
	return nil
}

func (l *Loop) applyKillIntents(ctx context.Context, t *tick) error {
	return l.eachPendingIntent(ctx, derive.VerbKill, func(intent derive.Intent) (handled, error) {
		latest, err := l.reconcile.LatestRunsByTicket(ctx)
		if err != nil {
			return handled{}, fmt.Errorf("latest runs: %w", err)
		}
		if run, ok := latest[intent.Ticket]; ok && run.Pgid.IsSome() && run.Outcome.IsNone() {
			return succeeded, l.cancelRun(t, string(intent.Ticket), run.Pgid.Unwrap())
		}
		return failedWith("no run is alive"), nil
	})
}

func (l *Loop) killOverdue(ctx context.Context, t *tick) error {
	snap, err := l.derive(ctx, t)
	if err != nil {
		return fmt.Errorf("derive: %w", err)
	}
	overdue := snap.Overdue()
	if len(overdue) == 0 {
		return nil
	}
	pending, err := l.reconcile.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return fmt.Errorf("list runs awaiting disposition: %w", err)
	}
	for _, run := range pending {
		if slices.Contains(overdue, derive.RunID(run.ID)) && !t.cancelled[run.Pgid] {
			l.logger.WarnContext(ctx, "killing command run past its deadline", "run", run.ID, "ticket", run.TicketID)
			if err := l.cancelRun(t, run.TicketID, run.Pgid); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *Loop) interruptForFollowUps(ctx context.Context, t *tick) error {
	intents, err := l.reconcile.PendingIntents(ctx, derive.VerbFollowUp)
	if err != nil {
		return fmt.Errorf("list pending follow-up intents: %w", err)
	}
	if len(intents) == 0 {
		return nil
	}
	latest, err := l.reconcile.LatestRunsByTicket(ctx)
	if err != nil {
		return fmt.Errorf("latest runs: %w", err)
	}
	cancelled := map[derive.TicketURL]bool{}
	now := l.clock.Now()
	for _, intent := range intents {
		if intent.HoldUntil.After(now) {
			continue
		}
		url := intent.Ticket
		run, ok := latest[url]
		if cancelled[url] || !ok || !run.Kind.Steerable() || run.Pgid.IsNone() || run.Outcome.IsSome() {
			continue
		}
		cancelled[url] = true
		if err := l.cancelRun(t, string(url), run.Pgid.Unwrap()); err != nil {
			return err
		}
	}
	return nil
}

func (l *Loop) reconcileRuns(ctx context.Context, t *tick, byTicket map[derive.TicketURL]reconcile.Ticket) error {
	pending, err := l.reconcile.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return fmt.Errorf("list runs awaiting disposition: %w", err)
	}
	for _, run := range pending {
		url := derive.TicketURL(run.TicketID)
		observed, seen := t.obs.Runs[url]
		if !seen || observed.Alive {
			if seen && !t.cancelled[run.Pgid] {
				continue
			}
			alive, err := l.observeRun(run, &t.obs, l.clock.Now())
			if err != nil {
				return err
			}
			if alive {
				continue
			}
		}
		if err := l.disposeRun(ctx, run, byTicket[url], t.obs); err != nil {
			return fmt.Errorf("dispose run %d of %s: %w", run.ID, run.TicketID, err)
		}
	}
	return nil
}

func (l *Loop) observeRuns(ctx context.Context, obs *derive.Observation) error {
	pending, err := l.reconcile.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return fmt.Errorf("list runs awaiting disposition: %w", err)
	}
	if obs.Runs == nil {
		obs.Runs = map[derive.TicketURL]derive.RunObservation{}
	}
	obs.Questions = map[derive.RunID]string{}
	now := l.clock.Now()
	for _, run := range pending {
		if _, err := l.observeRun(run, obs, now); err != nil {
			return err
		}
	}
	return nil
}

func (l *Loop) observeRun(run reconcile.PendingRun, obs *derive.Observation, now time.Time) (alive bool, err error) {
	alive, err = l.runner.Liveness(run.Pgid, run.ProcStartedAt, now)
	if err != nil {
		return false, fmt.Errorf("liveness for run %d: %w", run.ID, err)
	}
	url := derive.TicketURL(run.TicketID)
	if alive {
		obs.MarkAlive(url)
		return true, nil
	}
	obs.Runs[url] = derive.RunObservation{}
	id := derive.RunID(run.ID)
	question, wrote, err := l.readQuestionFile(id)
	if err != nil {
		return false, err
	}
	if wrote {
		obs.Questions[id] = question
	}
	return false, nil
}

func (l *Loop) disposeRun(
	ctx context.Context, run reconcile.PendingRun, ticket reconcile.Ticket, obs derive.Observation,
) error {
	exitCode := option.None[int]()
	if code, ok := l.runner.Reap(run.Pgid); ok {
		exitCode = option.Some(code)
	}
	lastMessage, _ := parseLog(l.logger, run.LogPath, "last message", agentlog.ParseLastMessage)
	outcome, err := l.outcomeFor(ctx, run, ticket, obs, exitCode, lastMessage)
	if err != nil {
		return fmt.Errorf("outcome: %w", err)
	}
	if _, step, known := l.stepOf(run); known {
		l.writeHandoff(run, step, lastMessage, outcome == derive.OutcomeFailed)
	}
	cost := option.None[float64]()
	metrics := option.None[agentlog.RunMetrics]()
	if m, ok := parseLog(l.logger, run.LogPath, "run metrics", agentlog.ParseMetrics); ok {
		cost = m.CostUSD
		metrics = option.Some(m)
	}
	disposition := reconcile.Disposition{
		RunID: derive.RunID(run.ID), Outcome: outcome, ExitCode: exitCode, Cost: cost,
		LastMessage: lastMessage, Metrics: metrics, EndedAt: l.clock.Now(),
	}
	if err := l.reconcile.RecordDisposition(ctx, disposition); err != nil {
		return fmt.Errorf("record disposition for run %d: %w", run.ID, err)
	}
	readings, _ := parseLog(l.logger, run.LogPath, "run readings", agentlog.ParseReadings)
	if err := l.usage.RecordRun(ctx, readings, l.cfg.ClaudeProjectsDir); err != nil {
		return fmt.Errorf("record readings for run %d: %w", run.ID, err)
	}
	if err := l.event(ctx, ticket.URL, reconcile.EventRunDisposed, outcome.String()); err != nil {
		return fmt.Errorf("append run disposed event: %w", err)
	}
	return nil
}

func (l *Loop) outcomeFor(
	ctx context.Context, run reconcile.PendingRun, ticket reconcile.Ticket, obs derive.Observation,
	exitCode option.Option[int], lastMessage option.Option[string],
) (derive.Outcome, error) {
	if run.Kind == derive.RunKindVerify {
		if exitCode == option.Some(0) {
			return derive.OutcomePassed, nil
		}
		return derive.OutcomeFailed, nil
	}
	if run.Kind.Steerable() {
		queued, err := l.followUpQueued(ctx, run.TicketID)
		if err != nil {
			return 0, fmt.Errorf("check queued follow-up for %s: %w", run.TicketID, err)
		}
		if queued {
			return derive.OutcomeContinued, nil
		}
	}
	questionFile := option.None[string]()
	if raw, ok := obs.Questions[derive.RunID(run.ID)]; ok {
		questionFile = option.Some(raw)
	}
	if question := derive.Asked(run.Kind, questionFile); question.IsSome() {
		if err := l.reconcile.RecordQuestion(ctx, derive.RunID(run.ID), question.Unwrap()); err != nil {
			return 0, fmt.Errorf("record question for run %d: %w", run.ID, err)
		}
		return derive.OutcomeAsked, nil
	}
	baseline := run.BaselineSHA
	w, step, known := l.stepOf(run)
	if known && len(w.Steps) > 1 {
		if !finalStep(w, step) {
			evidence := reconcile.StepEvidence{ExitCode: exitCode, Handoff: lastMessage}
			if !step.Command && !step.Writes && baseline != "" {
				var err error
				if evidence.Commits, err = l.runCommits(ctx, run, ticket, obs, baseline); err != nil {
					return 0, err
				}
			}
			return step.StepOutcome(evidence), nil
		}
		hasVerify := len(obs.Settings[ticket.Repo].VerifyCommand) > 0
		var err error
		if baseline, err = l.passBaseline(ctx, w, run, hasVerify); err != nil {
			return 0, fmt.Errorf("pass baseline for run %d: %w", run.ID, err)
		}
	}
	commits := 0
	if baseline != "" {
		var err error
		if commits, err = l.runCommits(ctx, run, ticket, obs, baseline); err != nil {
			return 0, err
		}
	}
	return derive.Disposition(commits), nil
}

func (l *Loop) followUpQueued(ctx context.Context, ticketURL string) (bool, error) {
	intents, err := l.reconcile.PendingIntents(ctx, derive.VerbFollowUp)
	if err != nil {
		return false, fmt.Errorf("list pending follow-up intents: %w", err)
	}
	now := l.clock.Now()
	return slices.ContainsFunc(intents, func(i derive.Intent) bool {
		return string(i.Ticket) == ticketURL && !i.HoldUntil.After(now)
	}), nil
}

const maxQuestionBytes = 4096

func (l *Loop) questionPath(runID derive.RunID) string {
	return filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.question", runID))
}

func (l *Loop) readQuestionFile(id derive.RunID) (question string, wrote bool, err error) {
	f, err := os.Open(l.questionPath(id))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("open question for run %d: %w", id, err)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxQuestionBytes))
	if closeErr := f.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		return "", false, fmt.Errorf("read question for run %d: %w", id, err)
	}
	return string(data), true, nil
}

func parseLog[T any](logger *slog.Logger, logPath, what string, parse func(string) (T, error)) (T, bool) {
	var zero T
	if logPath == "" {
		return zero, false
	}
	v, err := parse(logPath)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			logger.Warn("parse agent log", "what", what, "path", logPath, "err", err)
		}
		return zero, false
	}
	return v, true
}

func (l *Loop) runCommits(
	ctx context.Context, run reconcile.PendingRun, ticket reconcile.Ticket, obs derive.Observation, baseline string,
) (int, error) {
	commits, err := l.commitsSinceBaseline(ctx, ticket, obs, derive.SHA(baseline))
	if err != nil {
		return 0, fmt.Errorf("commits since baseline for run %d: %w", run.ID, err)
	}
	return commits, nil
}

func (l *Loop) commitsSinceBaseline(
	ctx context.Context, ticket reconcile.Ticket, obs derive.Observation, baselineSHA derive.SHA,
) (int, error) {
	if worktreePath := obs.Worktrees[ticket.Ref()]; worktreePath != "" {
		commits, err := git.CommitsSince(ctx, worktreePath, string(baselineSHA), "HEAD")
		if err != nil {
			return 0, fmt.Errorf("count commits in %s: %w", worktreePath, err)
		}
		return commits, nil
	}
	repoPath := l.checkout(ticket.Repo)
	localTip, localPresent, err := git.TipIfPresent(ctx, repoPath, "refs/heads/"+ticket.Branch)
	if err != nil {
		return 0, fmt.Errorf("read local tip of %s/%s: %w", ticket.Repo, ticket.Branch, err)
	}
	tips := make([]string, 0, 2)
	if localPresent {
		tips = append(tips, localTip)
	}
	if originTip, ok := obs.BranchTips[ticket.Ref()]; ok {
		tips = append(tips, string(originTip))
	}
	most := 0
	for _, tip := range tips {
		commits, err := git.CommitsSince(ctx, repoPath, string(baselineSHA), tip)
		if err != nil {
			return 0, fmt.Errorf("count commits on %s/%s: %w", ticket.Repo, ticket.Branch, err)
		}
		most = max(most, commits)
	}
	return most, nil
}
