package loop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/treepad"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type spawnSpec struct {
	ticket                           reconcile.Ticket
	worktree, baseline, hash, prompt string
	kind                             derive.RunKind
	choice                           reconcile.AgentChoice
	resumeSessionID, message         string
	workflow                         reconcile.Workflow
	step                             reconcile.Step
	verify                           []string
	cause                            derive.FollowUpCause
	review                           []derive.ReviewComment
	input                            reconcile.Input
	launchID                         int64
	round                            int
}

func (spec spawnSpec) session() reconcile.RunSession {
	switch {
	case spec.resumeSessionID != "":
		return reconcile.RunSession{JoinID: spec.resumeSessionID, Message: spec.message}
	case spec.kind.StartsSession():
		return reconcile.RunSession{StartNew: true, Message: spec.message}
	default:
		return reconcile.RunSession{}
	}
}

func (s start) spec(
	ticket reconcile.Ticket, launched derive.Ticket, worktree, baseline, hash string, pass []reconcile.StepRun,
) spawnSpec {
	return spawnSpec{
		ticket: ticket, worktree: worktree, baseline: baseline, hash: hash,
		kind: derive.RunKindAgent, prompt: stepPrompt(ticket, launched, s.step, pass), choice: launched.Choice,
		workflow: s.workflow, step: s.step, verify: s.verify, input: s.input,
		launchID: s.launchID, round: s.round,
	}
}

func agentPrompt(ticket reconcile.Ticket, launched derive.Ticket) string {
	prompt := reconcile.Compose(launched)
	if ticket.Body != "" {
		prompt += "\n\n## Ticket\n\n" + ticket.Body
	}
	return prompt
}

func (l *Loop) launchEligible(
	ctx context.Context, snap derive.Snapshot, t *tick, byTicket map[derive.TicketURL]reconcile.Ticket,
) error {
	for _, ticketURL := range snap.LaunchAfter(t.spawned) {
		if slices.Contains(t.spawned, ticketURL) {
			continue
		}
		entry, _ := snap.Entry(ticketURL)
		var err error
		if entry.Run.IsSome() {
			err = l.advancePass(ctx, t, byTicket[ticketURL], entry)
		} else {
			var begin start
			if begin, err = l.startOf(ctx, t, entry); err == nil {
				_, err = l.cutAndSpawn(ctx, t, byTicket[ticketURL], entry.Ticket,
					entry.Unlock.BaseBranch, entry.Unlock.BlockersMerged, entry.PromptHash, begin)
			}
		}
		if err != nil {
			return fmt.Errorf("%s: %w", ticketURL, err)
		}
	}
	return nil
}

func (l *Loop) cutAndSpawn(
	ctx context.Context, t *tick, ticket reconcile.Ticket, launched derive.Ticket, baseBranch string,
	blockersMerged bool, promptHash string, begin start,
) (derive.RunID, error) {
	branch := ticket.Branch
	repoPath := l.checkout(ticket.Repo)

	err := l.worktrees.New(ctx, repoPath, branch, "origin/"+baseBranch)
	if errors.Is(err, treepad.ErrPostHook) {
		l.logger.Warn("post hook failed after cutting worktree", "branch", branch, "err", err)
		err = nil
	}
	if err != nil {
		return l.recordCutFailure(ctx, ticket, promptHash, begin, err)
	}

	baselineSHA, err := l.baseline(ctx, ticket)
	if err != nil {
		return 0, err
	}

	worktrees, err := git.WorktreePaths(ctx, repoPath)
	if err != nil {
		return 0, fmt.Errorf("list worktrees after cutting %s: %w", branch, err)
	}
	worktreePath, ok := worktrees[branch]
	if !ok {
		return 0, fmt.Errorf("cut of %s reported success but git worktree list does not show it", branch)
	}

	spec := begin.spec(ticket, launched, worktreePath, baselineSHA, promptHash, nil)
	spec.prompt += reconcile.ComposeBase(launched, baseBranch, blockersMerged)
	runID, err := l.spawnRun(ctx, t, spec)
	if err != nil {
		return 0, fmt.Errorf("spawn agent in %s: %w", worktreePath, err)
	}
	return runID, nil
}

func (l *Loop) recordCutFailure(
	ctx context.Context, ticket reconcile.Ticket, promptHash string, begin start, cutErr error,
) (derive.RunID, error) {
	failed := reconcile.RunSkeleton{
		Ticket: ticket.URL, PromptHash: promptHash,
		Step: begin.step.Name, Workflow: begin.workflow.Ref,
	}
	failedID, insertErr := l.reconcile.InsertCutFailedRun(ctx, failed, l.clock.Now())
	if insertErr != nil {
		return 0, errors.Join(
			fmt.Errorf("cut %s: %w", ticket.Branch, cutErr),
			fmt.Errorf("record failed cut of %s: %w", ticket.Branch, insertErr),
		)
	}
	return failedID, l.event(ctx, ticket.URL, reconcile.EventCutFailed, cutErr.Error())
}

func (l *Loop) spawnRun(ctx context.Context, t *tick, spec spawnSpec) (id derive.RunID, err error) {
	spec, err = l.withDefaults(ctx, t, spec)
	if err != nil {
		return 0, err
	}
	ticket := spec.ticket
	id, sessionID, err := l.reconcile.InsertSessionRunSkeleton(ctx, reconcile.RunSkeleton{
		Ticket: ticket.URL, Kind: spec.kind, BaselineSHA: spec.baseline, PromptHash: spec.hash,
		Choice: spec.choice, Session: spec.session(), Cause: spec.cause,
		Step: spec.step.Name, Workflow: spec.workflow.Ref, Input: spec.input,
		LaunchID: spec.launchID, Round: spec.round,
	})
	if err != nil {
		return 0, fmt.Errorf("insert run skeleton for %s: %w", ticket.URL, err)
	}
	runID := int64(id)
	if err := l.recordStepQueued(ctx, spec); err != nil {
		return id, fmt.Errorf("trace run %d: %w", runID, err)
	}

	if spec.step.Command != reconcile.CommandNone && len(spec.verify) == 0 {
		return id, l.recordSkipped(ctx, t, spec, id)
	}

	spawnCfg, err := l.spawnConfig(ctx, spec, runID, sessionID)
	if err != nil {
		return id, err
	}
	logPath := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.jsonl", runID))
	logFile, err := os.Create(logPath)
	if err != nil {
		return id, fmt.Errorf("open log for run %d: %w", runID, err)
	}
	defer func() {
		if closeErr := logFile.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close log for run %d: %w", runID, closeErr))
		}
	}()
	spawnCfg.LogFile = logFile
	spawnCfg.OnExit = l.Nudge

	var result runner.SpawnResult
	if spec.step.Command == reconcile.CommandNone {
		result, err = l.harness.Spawn(ctx, harnessSpec(spawnCfg))
	} else {
		result, err = l.runner.Spawn(ctx, spawnCfg)
	}
	if err != nil {
		return id, l.recordSpawnFailure(ctx, ticket.URL, runID, err)
	}

	spawned := reconcile.Spawn{RunID: id, Pgid: result.Pid, StartedAt: l.clock.Now(), LogPath: logPath}
	if err := l.reconcile.RecordSpawn(ctx, spawned); err != nil {
		return id, fmt.Errorf("record spawn of run %d: %w", runID, err)
	}
	t.spawned = append(t.spawned, derive.TicketURL(ticket.URL))
	if spec.kind.IsCommand() {
		t.spawnedCommands++
	}
	detail := fmt.Sprintf("spawned pid %d in %s", result.Pid, spec.worktree)
	if spec.baseline != "" {
		detail += " from " + spec.baseline
	}
	return id, l.event(ctx, ticket.URL, reconcile.EventRunLaunched, detail)
}

func (l *Loop) withDefaults(ctx context.Context, t *tick, spec spawnSpec) (spawnSpec, error) {
	if spec.workflow.Ref.Name == "" {
		url := derive.TicketURL(spec.ticket.URL)
		ref := t.input.Runs[url].Workflow
		if ref == (reconcile.WorkflowRef{}) {
			ref = t.input.Memberships[url].Workflow
		}
		w, ok := t.input.Workflows[ref]
		if !ok {
			var err error
			if w, err = l.reconcile.CurrentWorkflow(ctx, config.DefaultWorkflow); err != nil {
				return spec, fmt.Errorf("resolve default workflow: %w", err)
			}
		}
		spec.workflow = w
		if spec.step.Name == "" {
			spec.step = w.Steps[0]
		}
	}
	switch {
	case spec.step.Command != reconcile.CommandNone:
		if spec.kind != derive.RunKindVerify {
			spec.kind = derive.RunKindCommand
		}
		spec.choice = reconcile.AgentChoice{}
	case spec.step.Model != "":
		spec.choice = reconcile.AgentChoice{Model: spec.step.Model}
	case spec.choice.Model == "":
		spec.choice.Model = config.AgentModel
	}
	return spec, nil
}

func (l *Loop) spawnConfig(
	ctx context.Context, spec spawnSpec, runID int64, sessionID string,
) (runner.SpawnConfig, error) {
	step := spec.step
	if step.Command != reconcile.CommandNone {
		return runner.SpawnConfig{AgentCommand: spec.verify, WorktreePath: spec.worktree}, nil
	}

	prompt := spec.prompt
	if len(spec.review) > 0 {
		attached, err := l.writeReviewAttachment(runID, spec.review)
		if err != nil {
			return runner.SpawnConfig{}, err
		}
		prompt = strings.ReplaceAll(prompt, l.reviewAttachmentPath(reconcile.RunIDPlaceholder), attached)
	}
	canAsk := len(step.Tools) == 0 || slices.Contains(step.Tools, "Write")
	if canAsk && spec.kind.Steerable() {
		prompt += reconcile.ComposeAsking(l.questionPath(derive.RunID(runID)))
	}
	promptPath := filepath.Join(l.ws.RunsDir, fmt.Sprintf("%d.prompt", runID))
	if err := os.WriteFile(promptPath, []byte(prompt), 0o600); err != nil {
		return runner.SpawnConfig{}, fmt.Errorf("write prompt for run %d: %w", runID, err)
	}
	if err := l.reconcile.RecordPrompt(ctx, derive.RunID(runID), prompt); err != nil {
		return runner.SpawnConfig{}, fmt.Errorf("store prompt for run %d: %w", runID, err)
	}
	systemPromptPath, err := l.systemPromptFor(runID, spec)
	if err != nil {
		return runner.SpawnConfig{}, err
	}

	mcpPath, err := l.mcpConfigFor(ctx, runID, spec.ticket.Repo)
	if err != nil {
		return runner.SpawnConfig{}, err
	}

	cfg := runner.SpawnConfig{
		AgentCommand:  l.cfg.AgentCommand,
		WorktreePath:  spec.worktree,
		SettingsPath:  l.ws.SettingsPath,
		MCPConfigPath: mcpPath,
		Model:         spec.choice.Model,
		Effort:        runnerEffort(spec.choice.Effort),
		Tools:         step.Tools,
		Prompt:        prompt,
		PromptPath:    promptPath,
		SessionID:     sessionID,
		Resume:        spec.resumeSessionID != "",
	}
	if spec.kind.TakesSystemPrompt() {
		cfg.SystemPromptPath = systemPromptPath
	}
	return cfg, nil
}

func harnessSpec(c runner.SpawnConfig) harness.Spec {
	return harness.Spec{
		WorktreePath: c.WorktreePath, SettingsPath: c.SettingsPath, SystemPromptPath: c.SystemPromptPath,
		MCPConfigPath: c.MCPConfigPath, Model: c.Model, Effort: c.Effort, Tools: c.Tools,
		Prompt: c.Prompt, PromptPath: c.PromptPath, Session: harness.Session{ID: c.SessionID, Resume: c.Resume},
		LogFile: c.LogFile, Env: c.Env, OnExit: c.OnExit,
	}
}

func (l *Loop) reviewAttachmentPath(runID string) string {
	return filepath.Join(l.ws.RunsDir, runID+"."+derive.ReviewAttachmentName)
}

func (l *Loop) writeReviewAttachment(runID int64, comments []derive.ReviewComment) (string, error) {
	raw, err := json.MarshalIndent(comments, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode review comments for run %d: %w", runID, err)
	}
	path := l.reviewAttachmentPath(strconv.FormatInt(runID, 10))
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", fmt.Errorf("write review comments for run %d: %w", runID, err)
	}
	return path, nil
}

func (l *Loop) recordSkipped(ctx context.Context, t *tick, spec spawnSpec, id derive.RunID) error {
	url := spec.ticket.URL
	commits := 0
	outcome := derive.OutcomePassed
	if finalStep(spec.workflow, spec.step) {
		baseline := spec.baseline
		if pass := spec.workflow.Pass(t.input.Passes[derive.TicketURL(url)]); len(pass) > 0 {
			baseline = pass[0].Baseline
		}
		var err error
		if commits, err = l.commitsSinceBaseline(ctx, spec.ticket, t.obs, derive.SHA(baseline)); err != nil {
			return fmt.Errorf("commits for skipped run %d: %w", id, err)
		}
		outcome = derive.Disposition(commits)
	}
	skipped := reconcile.Disposition{
		RunID: id, Outcome: outcome, ExitCode: option.Some(0), Cost: option.None[float64](),
		EndedAt: l.clock.Now(), Skipped: true, Verdict: option.Some(reconcile.VerdictSkipped), Commits: commits,
	}
	if err := l.reconcile.RecordDisposition(ctx, skipped); err != nil {
		return fmt.Errorf("record skipped run %d: %w", id, err)
	}
	if err := l.event(ctx, url, reconcile.EventRunDisposed, outcome.String()); err != nil {
		return err
	}
	if spec.launchID == 0 {
		return nil
	}
	run := reconcile.PendingRun{ID: int64(id), TicketID: url, Step: spec.step.Name}
	evidence := reconcile.StepEvidence{ExitCode: option.Some(0), Commits: commits, Skipped: true}
	return l.recordFactoryOutcome(ctx, t.input, spec.workflow, run, evidence)
}

func (l *Loop) recordSpawnFailure(ctx context.Context, ticketURL string, runID int64, spawnErr error) error {
	failed := reconcile.Disposition{
		RunID: derive.RunID(runID), Outcome: derive.Disposition(0),
		ExitCode: option.None[int](), Cost: option.None[float64](), EndedAt: l.clock.Now(),
	}
	if err := l.reconcile.RecordDisposition(ctx, failed); err != nil {
		return errors.Join(
			fmt.Errorf("spawn run %d: %w", runID, spawnErr),
			fmt.Errorf("record disposition for failed spawn of run %d: %w", runID, err),
		)
	}
	return l.event(ctx, ticketURL, reconcile.EventSpawnFailed, spawnErr.Error())
}

func runnerEffort(e option.Option[reconcile.Effort]) option.Option[runner.Effort] {
	v, ok := e.Get()
	if !ok {
		return option.None[runner.Effort]()
	}
	return option.Some(runner.Effort(v))
}
