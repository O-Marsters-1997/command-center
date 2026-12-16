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
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func (l *Loop) cancelRun(t *tick, ticketURL string, pgid int) error {
	if err := l.harness.Cancel(pgid); err != nil {
		return fmt.Errorf("cancel %s (pgid %d): %w", ticketURL, pgid, err)
	}
	t.cancelled[pgid] = true
	return nil
}

func (l *Loop) applyKillIntents(ctx context.Context, in derive.Input, t *tick) error {
	return l.eachPendingIntent(ctx, in, derive.VerbKill, func(intent derive.Intent) (handled, error) {
		if run, ok := in.Runs[intent.Ticket]; ok && run.Pgid.IsSome() && run.Outcome.IsNone() {
			return succeeded, l.cancelRun(t, string(intent.Ticket), run.Pgid.Unwrap())
		}
		return failedWith("no run is alive"), nil
	})
}

func (l *Loop) applyTakeOverIntents(ctx context.Context, in derive.Input, t *tick) error {
	return l.eachPendingIntent(ctx, in, derive.VerbTakeOver, func(intent derive.Intent) (handled, error) {
		if run, ok := in.Runs[intent.Ticket]; ok && run.Pgid.IsSome() && run.Outcome.IsNone() {
			if err := l.cancelRun(t, string(intent.Ticket), run.Pgid.Unwrap()); err != nil {
				return handled{}, err
			}
		}
		if err := l.reconcile.SetTaken(ctx, intent.Ticket, l.clock.Now()); err != nil {
			return handled{}, fmt.Errorf("take over %s: %w", intent.Ticket, err)
		}
		return succeeded, nil
	})
}

func (l *Loop) applyHandBackIntents(ctx context.Context, in derive.Input) error {
	return l.eachPendingIntent(ctx, in, derive.VerbHandBack, func(intent derive.Intent) (handled, error) {
		if err := l.reconcile.ClearTaken(ctx, intent.Ticket); err != nil {
			return handled{}, fmt.Errorf("hand back %s: %w", intent.Ticket, err)
		}
		return succeeded, nil
	})
}

func (l *Loop) killOverdue(ctx context.Context, f reconcile.Frame, t *tick) error {
	overdue := f.Snapshot.Overdue()
	for _, run := range f.Input.Pending {
		if slices.Contains(overdue, derive.RunID(run.ID)) && !t.cancelled[run.Pgid] {
			l.ticketLogger(run.TicketID, run.ID, f.Input.Memberships[derive.TicketURL(run.TicketID)].LaunchID).
				WarnContext(ctx, "killing command run past its deadline")
			if err := l.cancelRun(t, run.TicketID, run.Pgid); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *Loop) interruptForFollowUps(in derive.Input, t *tick) error {
	cancelled := map[derive.TicketURL]bool{}
	now := l.clock.Now()
	for _, intent := range pendingIntents(in, derive.VerbFollowUp) {
		if intent.HeldAt(now) {
			continue
		}
		url := intent.Ticket
		run, ok := in.Runs[url]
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

func (l *Loop) reconcileRuns(
	ctx context.Context, in derive.Input, t *tick, byTicket map[derive.TicketURL]reconcile.Ticket,
) error {
	for _, run := range in.Pending {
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
		if err := l.disposeRun(ctx, in, run, byTicket[url], t.obs); err != nil {
			return fmt.Errorf("dispose run %d of %s: %w", run.ID, run.TicketID, err)
		}
	}
	return nil
}

func (l *Loop) observeRuns(in derive.Input, obs *derive.Observation) error {
	if obs.Runs == nil {
		obs.Runs = map[derive.TicketURL]derive.RunObservation{}
	}
	obs.Questions = map[derive.RunID]string{}
	now := l.clock.Now()
	for _, run := range in.Pending {
		if _, err := l.observeRun(run, obs, now); err != nil {
			return err
		}
	}
	return nil
}

func (l *Loop) observeRun(run reconcile.PendingRun, obs *derive.Observation, now time.Time) (alive bool, err error) {
	alive, err = l.harness.Liveness(run.Pgid, run.ProcStartedAt, now)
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

func (l *Loop) ticketLogger(ticket string, runID, launchID int64) *slog.Logger {
	logger := l.logger.With("ticket", ticket)
	if runID != 0 {
		logger = logger.With("run_id", runID)
	}
	if launchID != 0 {
		logger = logger.With("launch_id", launchID)
	}
	return logger
}

func (l *Loop) disposeRun(
	ctx context.Context, in derive.Input, run reconcile.PendingRun, ticket reconcile.Ticket, obs derive.Observation,
) error {
	exitCode := option.None[int]()
	if code, ok := l.harness.Reap(run.Pgid); ok {
		exitCode = option.Some(code)
	}
	logger := l.ticketLogger(run.TicketID, run.ID, in.Memberships[derive.TicketURL(run.TicketID)].LaunchID)
	agent := l.agentOutcome(logger, run.LogPath)
	lastMessage := agent.Handoff
	outcome, commits, err := l.outcomeFor(ctx, in, run, ticket, obs, exitCode, lastMessage)
	if err != nil {
		return fmt.Errorf("outcome: %w", err)
	}
	w, step, known := stepOf(in, run)
	evidence := reconcile.StepEvidence{
		ExitCode: exitCode, Commits: commits, Handoff: lastMessage, Asked: outcome == derive.OutcomeAsked,
	}
	verdict := option.None[reconcile.Verdict]()
	if known {
		l.writeHandoff(run, step, lastMessage, outcome == derive.OutcomeFailed)
		verdict = option.Some(step.Verdict(evidence))
	}
	disposition := reconcile.Disposition{
		RunID: derive.RunID(run.ID), Outcome: outcome, ExitCode: exitCode,
		LastMessage: lastMessage, EndedAt: l.clock.Now(), Commits: commits, Verdict: verdict,
	}
	if err := l.recordRunSpend(ctx, logger, disposition, run.LogPath, agent); err != nil {
		return err
	}
	if err := l.event(ctx, ticket.URL, reconcile.EventRunDisposed, outcome.String()); err != nil {
		return fmt.Errorf("append run disposed event: %w", err)
	}
	if known && in.Memberships[derive.TicketURL(run.TicketID)].LaunchID != 0 {
		if err := l.recordFactoryOutcome(ctx, in, w, run, evidence); err != nil {
			return fmt.Errorf("record factory outcome for run %d: %w", run.ID, err)
		}
	}
	return nil
}

func (l *Loop) recordRunSpend(
	ctx context.Context, logger *slog.Logger, d reconcile.Disposition, logPath string, agent harness.Outcome,
) error {
	d.Cost = option.Some(0.0)
	if m, ok := parseLog(logger, logPath, "run metrics", l.logs.Metrics); ok {
		d.Cost = option.Some(m.Weight)
		d.Metrics = option.Some(m)
	}
	if err := l.reconcile.RecordDisposition(ctx, d); err != nil {
		return fmt.Errorf("record disposition for run %d: %w", d.RunID, err)
	}
	var requests []spend.Request
	if len(agent.Readings) > 0 {
		var err error
		requests, err = l.harness.LocalRequests(time.Time{}, l.clock.Now().Add(24*time.Hour))
		if err != nil {
			return fmt.Errorf("load requests for run %d: %w", d.RunID, err)
		}
	}
	if err := l.usage.RecordRun(ctx, agent.Readings, requests); err != nil {
		return fmt.Errorf("record readings for run %d: %w", d.RunID, err)
	}
	return nil
}

func (l *Loop) outcomeFor(
	ctx context.Context, in derive.Input, run reconcile.PendingRun, ticket reconcile.Ticket, obs derive.Observation,
	exitCode option.Option[int], lastMessage option.Option[string],
) (outcome derive.Outcome, commits int, err error) {
	if run.Kind == derive.RunKindVerify {
		if exitCode == option.Some(0) {
			return derive.OutcomePassed, 0, nil
		}
		return derive.OutcomeFailed, 0, nil
	}
	if run.Kind.Steerable() && l.followUpQueued(in, run.TicketID) {
		return derive.OutcomeContinued, 0, nil
	}
	questionFile := option.None[string]()
	if raw, ok := obs.Questions[derive.RunID(run.ID)]; ok {
		questionFile = option.Some(raw)
	}
	if question := derive.Asked(run.Kind, questionFile); question.IsSome() {
		if err := l.reconcile.RecordQuestion(ctx, derive.RunID(run.ID), question.Unwrap()); err != nil {
			return 0, 0, fmt.Errorf("record question for run %d: %w", run.ID, err)
		}
		return derive.OutcomeAsked, 0, nil
	}
	baseline := run.BaselineSHA
	w, step, known := stepOf(in, run)
	staged := known && len(w.Steps) > 1
	final := !staged || finalStep(w, step)
	if staged && final {
		baseline = passBaseline(in, w, run)
	}
	if baseline != "" && (final || step.Command == reconcile.CommandNone && !step.Writes) {
		if commits, err = l.runCommits(ctx, run, ticket, obs, baseline); err != nil {
			return 0, 0, err
		}
	}
	if staged && !final {
		evidence := reconcile.StepEvidence{ExitCode: exitCode, Handoff: lastMessage, Commits: commits}
		if step.Passed(evidence) {
			return derive.OutcomePassed, commits, nil
		}
		return derive.OutcomeFailed, commits, nil
	}
	return derive.Disposition(commits), commits, nil
}

func (l *Loop) followUpQueued(in derive.Input, ticketURL string) bool {
	now := l.clock.Now()
	return slices.ContainsFunc(pendingIntents(in, derive.VerbFollowUp), func(i derive.Intent) bool {
		return string(i.Ticket) == ticketURL && !i.HeldAt(now)
	})
}

const maxQuestionBytes = 16384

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

func (l *Loop) agentOutcome(logger *slog.Logger, logPath string) harness.Outcome {
	agent, _ := parseLog(logger, logPath, "run outcome", func(logPath string) (harness.Outcome, error) {
		return l.harness.Outcome(harness.RunFiles{LogPath: logPath})
	})
	return agent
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
