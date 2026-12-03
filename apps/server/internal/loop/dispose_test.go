package loop_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

const (
	killedRunAssistantLine = `{"type":"assistant","request_id":"r1","message":{"model":"claude-sonnet-5",` +
		`"usage":{"input_tokens":12,"output_tokens":8},"content":[]}}` + "\n"
	killedRunResultLine = `{"type":"result","total_cost_usd":0.42}` + "\n"
)

func TestDispose(t *testing.T) {
	t.Parallel()

	t.Run("judges a dead run by commits after its own baseline", func(t *testing.T) {
		t.Parallel()
		f := newRunFixture(t)
		f.spawn(t, 999, f.baseline, "/state/runs/1.jsonl")
		fake := &runnertest.Runner{}
		fake.Exit(999, 0)
		f.tick(t, f.worktreeObs(), fake)
		if got := f.latest(t); got.Outcome != option.Some(derive.OutcomeFailed) || got.ExitCode != option.Some(0) {
			t.Fatalf("first run = outcome %v, exit %v, want failed with exit 0", got.Outcome, got.ExitCode)
		}

		gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "agent work")
		newBaseline := gittest.Run(t, f.repoPath, "rev-parse", "refs/heads/cc-1")
		gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "more agent work")
		f.spawn(t, 1000, newBaseline, "/state/runs/2.jsonl")
		fake.Exit(1000, 0)
		f.tick(t, f.worktreeObs(), fake)

		if got := f.latest(t).Outcome; got != option.Some(derive.OutcomePush) {
			t.Errorf("second run outcome = %v, want push", got)
		}
	})

	t.Run("judges a dead run by the origin tip when the worktree is gone", func(t *testing.T) {
		t.Parallel()
		f := newRunFixture(t)
		gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "agent work")
		gittest.Run(t, f.worktreePath, "push", "-q", "origin", "cc-1")
		originTip := gittest.Run(t, f.repoPath, "rev-parse", "refs/remotes/origin/cc-1")
		gittest.Run(t, f.repoPath, "worktree", "remove", "--force", f.worktreePath)
		f.spawn(t, 999, f.baseline, "/state/runs/1.jsonl")
		fake := &runnertest.Runner{}
		fake.Exit(999, 0)

		obs := derive.Observation{BranchTips: map[derive.BranchRef]derive.SHA{branchRef("repo",
			"cc-1"): derive.SHA(originTip)}}
		f.tick(t, obs, fake)

		if got := f.latest(t).Outcome; got != option.Some(derive.OutcomePush) {
			t.Errorf("outcome = %v, want push", got)
		}
	})

	t.Run("counts unpushed commits on the local branch when the worktree is gone", func(t *testing.T) {
		t.Parallel()
		f := newRunFixture(t)
		gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "agent work")
		gittest.Run(t, f.repoPath, "worktree", "remove", "--force", f.worktreePath)
		f.spawn(t, 999, f.baseline, "/state/runs/1.jsonl")
		fake := &runnertest.Runner{}
		fake.Exit(999, 0)

		f.tick(t, derive.Observation{}, fake)

		if got := f.latest(t).Outcome; got != option.Some(derive.OutcomePush) {
			t.Errorf("outcome = %v, want push", got)
		}
	})

	t.Run("keeps the run's final message after disposal", func(t *testing.T) {
		t.Parallel()
		f := newRunFixture(t)
		f.spawn(t, 999, f.baseline, writeLog(t, killedRunAssistantLine+
			`{"type":"result","result":"Opened the PR.","total_cost_usd":0.42}`+"\n"))
		fake := &runnertest.Runner{}
		fake.Exit(999, 0)
		f.tick(t, f.worktreeObs(), fake)

		activities, err := f.store.Activities(t.Context())
		if err != nil {
			t.Fatalf("Activities: %v", err)
		}
		if len(activities) != 1 || activities[0].LastMessage != "Opened the PR." {
			t.Errorf("Activities() = %+v, want one ticket with last message %q", activities, "Opened the PR.")
		}
	})

	t.Run("records the run's utilization readings", func(t *testing.T) {
		t.Parallel()
		f := newRunFixture(t)
		line := `{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{` +
			`"five_hour":{"utilization":0.05,"resetsAt":1787665200},` +
			`"seven_day":{"utilization":0.19,"resetsAt":1788159600}}}}` + "\n"
		f.spawn(t, 999, f.baseline, writeLog(t, line))
		fake := &runnertest.Runner{}
		fake.Exit(999, 0)
		f.tick(t, f.worktreeObs(), fake)

		runs := f.usage.Runs()
		if len(runs) != 1 {
			t.Fatalf("usage.RecordRun calls = %d, want 1", len(runs))
		}
		got := map[agentlog.Window]float64{}
		for _, reading := range runs[0].Readings {
			got[reading.Window] = reading.Utilization
		}
		want := map[agentlog.Window]float64{agentlog.FiveHour: 0.05, agentlog.SevenDay: 0.19}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("usage.RecordRun readings utilization mismatch (-want +got):\n%s", diff)
		}
		if runs[0].ProjectsDir != f.cfg.ClaudeProjectsDir {
			t.Errorf("usage.RecordRun projectsDir = %q, want %q", runs[0].ProjectsDir, f.cfg.ClaudeProjectsDir)
		}
	})

	disposeKilledRun := func(
		t *testing.T, log string,
	) (cost map[agentlog.Window]float64, readings []agentlog.Reading) {
		t.Helper()
		f := newRunFixture(t)
		f.spawn(t, 999, f.baseline, writeLog(t, log))
		fake := &runnertest.Runner{}
		fake.Exit(999, 137)
		f.tick(t, f.worktreeObs(), fake)

		if got := f.latest(t).Outcome; got != option.Some(derive.OutcomeFailed) {
			t.Errorf("outcome = %v, want failed", got)
		}
		spent, err := usage.New(cctest.Pool(f.store), nil).Spend(t.Context(), testAt.Add(time.Hour))
		if err != nil {
			t.Fatalf("Spend: %v", err)
		}
		runs := f.usage.Runs()
		if len(runs) != 1 {
			t.Fatalf("usage.RecordRun calls = %d, want 1", len(runs))
		}
		return spent.CCUSD, runs[0].Readings
	}

	t.Run("a killed run with an unsettled log records no cost", func(t *testing.T) {
		t.Parallel()
		cost, readings := disposeKilledRun(t, killedRunAssistantLine+
			`{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{`+
			`"five_hour":{"utilization":0.05,"resetsAt":1787665200}}}}`+"\n"+`{"type":"result","total_cost_usd":`)

		if cost[agentlog.FiveHour] != 0 {
			t.Errorf("CCCostUSD()[five_hour] = %v, want 0", cost[agentlog.FiveHour])
		}
		if len(readings) != 1 || readings[0].Window != agentlog.FiveHour || readings[0].Utilization != 0.05 {
			t.Errorf("usage.RecordRun readings = %+v, want one five_hour reading at 0.05", readings)
		}
	})

	t.Run("a killed run whose log settled records its cost", func(t *testing.T) {
		t.Parallel()
		cost, _ := disposeKilledRun(t, killedRunAssistantLine+killedRunResultLine)

		if cost[agentlog.FiveHour] != 0.42 {
			t.Errorf("CCCostUSD()[five_hour] = %v, want 0.42", cost[agentlog.FiveHour])
		}
	})
}
