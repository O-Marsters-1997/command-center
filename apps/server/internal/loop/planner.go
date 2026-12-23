package loop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

const (
	planSpecFile = "spec.md"
	planFile     = "plan.json"
)

func (l *Loop) planDir(planID int64) string {
	return filepath.Join(l.ws.RunsDir, fmt.Sprintf("plan-%d", planID))
}

func (l *Loop) advancePlans(ctx context.Context) error {
	jobs, err := l.reconcile.PlanJobs(ctx)
	if err != nil {
		return fmt.Errorf("load planning plans: %w", err)
	}
	for _, job := range jobs {
		if err := l.advancePlan(ctx, job); err != nil {
			return fmt.Errorf("plan %d of %s: %w", job.ID, job.Feature, err)
		}
	}
	return nil
}

func (l *Loop) advancePlan(ctx context.Context, job reconcile.PlanJob) error {
	next := 0
	for _, r := range job.Runs {
		if r.Passed {
			next++
		}
	}
	if n := len(job.Runs); n > 0 && !job.Runs[n-1].Ended {
		alive, failure, err := l.settlePlanRun(ctx, job.Runs[n-1])
		switch {
		case err != nil:
			return err
		case alive:
			return nil
		case failure != "":
			return l.refusePlan(ctx, job, failure)
		case job.Runs[n-1].Pgid != 0:
			next++
		}
	}
	switch {
	case len(job.Planner) == 0:
		return l.refusePlan(ctx, job, "the pinned workflow revision has no planner")
	case next < len(job.Planner):
		return l.spawnPlanStep(ctx, job, job.Planner[next])
	}
	return l.concludePlan(ctx, job)
}

func (l *Loop) settlePlanRun(ctx context.Context, run reconcile.PlanRun) (alive bool, failure string, err error) {
	exit := option.None[int]()
	if run.Pgid != 0 {
		if alive, err = l.harness.Liveness(run.Pgid, run.StartedAt, l.clock.Now()); err != nil {
			return false, "", fmt.Errorf("liveness for plan run %d: %w", run.ID, err)
		}
		if alive {
			return true, "", nil
		}
		if code, ok := l.harness.Reap(run.Pgid); ok {
			exit = option.Some(code)
		}
	}
	switch {
	case run.Pgid == 0:
		return false, "", l.disposePlanRun(ctx, run, exit, false)
	case exit.IsNone():
		failure = fmt.Sprintf("step %s ended without a recorded exit status", run.Step)
	case exit.Unwrap() != 0:
		failure = fmt.Sprintf("step %s exited with code %d", run.Step, exit.Unwrap())
	}
	return false, failure, l.disposePlanRun(ctx, run, exit, failure == "")
}

func (l *Loop) disposePlanRun(ctx context.Context, run reconcile.PlanRun, exit option.Option[int], passed bool) error {
	outcome := derive.OutcomePassed
	if !passed {
		outcome = derive.OutcomeFailed
	}
	logger := l.logger.With("plan_run_id", run.ID)
	agent, _ := parseLog(logger, run.LogPath, "run outcome", func(logPath string) (harness.Outcome, error) {
		return l.harness.Outcome(harness.RunFiles{LogPath: logPath})
	})
	d := reconcile.Disposition{RunID: derive.RunID(run.ID), Outcome: outcome, ExitCode: exit, EndedAt: l.clock.Now()}
	return l.recordRunSpend(ctx, logger, d, run.LogPath, agent)
}

func (l *Loop) spawnPlanStep(ctx context.Context, job reconcile.PlanJob, step reconcile.Step) (err error) {
	dir := l.planDir(job.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create scratch directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, planSpecFile), []byte(job.Spec), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", planSpecFile, err)
	}
	if err := os.Remove(filepath.Join(dir, planFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear %s: %w", planFile, err)
	}
	pinned := reconcile.WorkflowRef{Name: job.Workflow, Revision: job.WorkflowRevision}
	id, err := l.reconcile.InsertPlanRun(ctx, job.ID, step.Name, pinned)
	if err != nil {
		return fmt.Errorf("start plan run: %w", err)
	}
	prompt := fmt.Sprintf("Plan the feature %s. Do your step now. The spec is %s here.", job.Feature, planSpecFile)
	promptPath := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.prompt", id))
	systemPath := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.system.md", id))
	logPath := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.jsonl", id))
	if err := os.WriteFile(promptPath, []byte(prompt), 0o600); err != nil {
		return fmt.Errorf("write prompt for plan run %d: %w", id, err)
	}
	if err := os.WriteFile(systemPath, []byte(agentSystemPrompt+"\n"+step.Prompt), 0o600); err != nil {
		return fmt.Errorf("write system prompt for plan run %d: %w", id, err)
	}
	logFile, err := os.Create(logPath)
	if err != nil {
		return fmt.Errorf("open log for plan run %d: %w", id, err)
	}
	defer func() {
		if closeErr := logFile.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close log for plan run %d: %w", id, closeErr))
		}
	}()
	model := step.Model
	if model == "" {
		model = config.AgentModel
	}
	spawned, spawnErr := l.harness.Spawn(ctx, harness.Spec{
		WorktreePath: dir, SettingsPath: l.ws.SettingsPath, SystemPromptPath: systemPath, Model: model,
		Effort: runnerEffort(step.Effort), Tools: step.Tools,
		Prompt: prompt, PromptPath: promptPath, LogFile: logFile, OnExit: l.Nudge,
	})
	if spawnErr != nil {
		if err := l.disposePlanRun(ctx, reconcile.PlanRun{ID: id}, option.None[int](), false); err != nil {
			return errors.Join(spawnErr, err)
		}
		return l.refusePlan(ctx, job, fmt.Sprintf("step %s did not start: %v", step.Name, spawnErr))
	}
	err = l.reconcile.RecordSpawn(ctx, reconcile.Spawn{
		RunID: derive.RunID(id), Pgid: spawned.Pid, StartedAt: l.clock.Now(), LogPath: logPath,
	})
	if err != nil {
		return fmt.Errorf("record spawn of plan run %d: %w", id, err)
	}
	return nil
}

func (l *Loop) concludePlan(ctx context.Context, job reconcile.PlanJob) error {
	raw, err := os.ReadFile(filepath.Join(l.planDir(job.ID), planFile))
	if errors.Is(err, fs.ErrNotExist) {
		return l.refusePlan(ctx, job, "the planner wrote no "+planFile)
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", planFile, err)
	}
	var file reconcile.PlanFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return l.refusePlan(ctx, job, fmt.Sprintf("%s does not match the plan schema: %v", planFile, err))
	}
	if err := file.Validate(); err != nil {
		return l.refusePlan(ctx, job, err.Error())
	}
	if err := l.reconcile.ProposePlan(ctx, job.ID, file); err != nil {
		return fmt.Errorf("propose plan: %w", err)
	}
	l.removePlanDir(job.ID)
	return nil
}

func (l *Loop) refusePlan(ctx context.Context, job reconcile.PlanJob, reason string) error {
	if err := l.reconcile.RefusePlan(ctx, job.ID, reason, l.clock.Now()); err != nil {
		return fmt.Errorf("refuse plan: %w", err)
	}
	l.removePlanDir(job.ID)
	return nil
}

func (l *Loop) removePlanDir(planID int64) {
	if err := os.RemoveAll(l.planDir(planID)); err != nil {
		l.logger.Warn("remove plan scratch directory", "plan_id", planID, "err", err)
	}
}
