package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
)

// Agent simulates a run's stream-json log and commits scenario files with real Git.
type Agent struct {
	clock  loop.Clock
	issues []issue
	seed   int64

	mu      sync.Mutex
	runs    map[int]*agentRun
	nextPid int
	spawns  map[int]int
}

type agentRun struct {
	issue     issue
	worktree  string
	logPath   string
	started   time.Time
	turns     int
	tokensIn  int
	tokensOut int
	finished  bool
	attempt   int
	exitCode  int
	rng       *rand.Rand
	onExit    func()
}

func newAgent(clock loop.Clock, issues []issue, seed int64) *Agent {
	return &Agent{
		clock: clock, issues: issues, runs: map[int]*agentRun{}, spawns: map[int]int{},
		seed: seed,
	}
}

func (a *Agent) Spawn(ctx context.Context, cfg runner.SpawnConfig) (runner.SpawnResult, error) {
	branch, err := git(ctx, cfg.WorktreePath, "branch", "--show-current")
	if err != nil {
		return runner.SpawnResult{}, fmt.Errorf("read current branch of %s: %w", cfg.WorktreePath, err)
	}
	ownerIdx := slices.IndexFunc(a.issues, func(i issue) bool { return i.branch == branch })
	if ownerIdx < 0 {
		return runner.SpawnResult{}, fmt.Errorf("no scenario ticket owns branch %s", branch)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.nextPid++
	a.spawns[a.issues[ownerIdx].number]++
	owner := a.issues[ownerIdx]
	//nolint:gosec // reproducible demo data, not security
	rng := rand.New(rand.NewPCG(uint64(a.seed), uint64(owner.number)))
	run := &agentRun{
		issue:    owner,
		worktree: cfg.WorktreePath,
		logPath:  cfg.LogFile.Name(),
		started:  a.clock.Now(),
		rng:      rng,
		attempt:  a.spawns[owner.number],
		onExit:   cfg.OnExit,
	}
	a.runs[a.nextPid] = run
	if err := run.write(map[string]any{"type": "system", "subtype": "init", "session_id": branch}); err != nil {
		return runner.SpawnResult{}, fmt.Errorf("write init line for %s: %w", branch, err)
	}
	return runner.SpawnResult{Pid: a.nextPid}, nil
}

// Step advances live agent runs to the current simulation time.
func (a *Agent) Step(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.clock.Now()
	for _, pid := range slices.Sorted(maps.Keys(a.runs)) {
		run := a.runs[pid]
		if run.finished {
			continue
		}
		if _, err := os.Stat(run.worktree); errors.Is(err, os.ErrNotExist) {
			run.finished = true
			continue
		}
		if err := run.turn(now); err != nil {
			return fmt.Errorf("play turn for %s: %w", run.issue.branch, err)
		}
		if now.Before(run.started.Add(run.issue.AgentAfter)) {
			continue
		}
		if err := run.finish(ctx, now); err != nil {
			return fmt.Errorf("finish run for %s: %w", run.issue.branch, err)
		}
		if run.onExit != nil {
			run.onExit()
		}
	}
	return nil
}

var readOnlyTools = []string{"Read", "Grep", "Glob"}

func (r *agentRun) turn(now time.Time) error {
	in, out := 200+r.rng.IntN(800), 50+r.rng.IntN(200)
	r.turns++
	r.tokensIn += in
	r.tokensOut += out
	content := []map[string]any{{"type": "text", "text": "working on " + r.issue.Title}}
	files := slices.Sorted(maps.Keys(r.issue.Files))
	for i := range 1 + r.rng.IntN(3) {
		content = append(content, map[string]any{
			"type": "tool_use", "id": fmt.Sprintf("tool-%s-%d-%d", r.issue.ID, r.turns, i),
			"name":  readOnlyTools[r.rng.IntN(len(readOnlyTools))],
			"input": map[string]string{"file_path": files[r.rng.IntN(len(files))]},
		})
	}
	return r.write(map[string]any{
		"type": "assistant", "timestamp": now, "request_id": fmt.Sprintf("req-%s-%d", r.issue.ID, r.turns),
		"message": map[string]any{
			"model":   "claude-sonnet-5",
			"usage":   map[string]int{"input_tokens": in, "output_tokens": out},
			"content": content,
		},
	})
}

func (r *agentRun) rateLimitEvent(now time.Time) map[string]any {
	window := func(span time.Duration, base, ramp float64) map[string]any {
		into := now.Sub(simStart) % span
		utilization := base + ramp*into.Hours()/span.Hours() + 0.04*r.rng.Float64()
		return map[string]any{"utilization": utilization, "resetsAt": now.Add(span - into).Unix()}
	}
	return map[string]any{
		"type": "rate_limit_event",
		"rate_limit_info": map[string]any{"unifiedWindows": map[string]any{
			string(agentlog.FiveHour): window(5*time.Hour, 0.3, 0.5),
			string(agentlog.SevenDay): window(7*24*time.Hour, 0.25, 0.4),
		}},
	}
}

func (r *agentRun) finish(ctx context.Context, now time.Time) error {
	if err := r.write(r.rateLimitEvent(now)); err != nil {
		return fmt.Errorf("write rate limit event: %w", err)
	}
	if r.issue.Result == resultCrash && r.attempt == 1 {
		r.finished = true
		r.exitCode = 1
		return r.write(map[string]any{"type": "result", "subtype": "error_during_execution", "is_error": true})
	}
	if err := r.commitWork(ctx); err != nil {
		return fmt.Errorf("commit work: %w", err)
	}
	r.finished = true
	return r.write(map[string]any{
		"type": "result", "subtype": "success", "num_turns": r.turns,
		"duration_ms":    now.Sub(r.started).Milliseconds(),
		"total_cost_usd": float64(r.tokensIn+r.tokensOut) / 1e6,
		"usage":          map[string]int{"input_tokens": r.tokensIn, "output_tokens": r.tokensOut},
	})
}

func (r *agentRun) commitWork(ctx context.Context) error {
	files := maps.Clone(r.issue.Files)
	if r.issue.Result == resultConflict {
		for name := range files {
			files[name] = "package main // " + r.issue.ID + "\n"
		}
	}
	return commitAll(ctx, r.worktree, "implement "+r.issue.Title, files)
}

func (r *agentRun) write(line map[string]any) error {
	encoded, err := json.Marshal(line)
	if err != nil {
		return fmt.Errorf("encode log line: %w", err)
	}
	f, err := os.OpenFile(r.logPath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("open log %s: %w", r.logPath, err)
	}
	_, werr := f.Write(append(encoded, '\n'))
	return errors.Join(werr, f.Close())
}

func (a *Agent) Liveness(pgid int, _, _ time.Time) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	run, ok := a.runs[pgid]
	return ok && !run.finished, nil
}

func (a *Agent) Cancel(pgid int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if run, ok := a.runs[pgid]; ok {
		run.finished = true
	}
	return nil
}

func (a *Agent) Reap(pid int) (int, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	run, ok := a.runs[pid]
	if !ok {
		return 0, false
	}
	return run.exitCode, run.finished
}

var _ runner.Runner = (*Agent)(nil)
