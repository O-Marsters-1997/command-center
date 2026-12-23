package loop_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

const (
	killedRunAssistantLine = `{"type":"assistant","request_id":"r1","message":{"model":"claude-sonnet-5",` +
		`"usage":{"input_tokens":12,"output_tokens":8},"content":[]}}` + "\n"
	killedRunResultLine = `{"type":"result","total_cost_usd":0.42,` +
		`"usage":{"input_tokens":100,"output_tokens":20}}` + "\n"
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

	t.Run("records the step verdict and one factory event for the pinned workflow", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name        string
			commit      bool
			wantVerdict string
			wantEvent   storepkg.EventKind
		}{
			{name: "no commits parks", wantVerdict: "failed", wantEvent: storepkg.EventFactoryParked},
			{name: "a commit hands on to the check", commit: true, wantVerdict: "passed", wantEvent: storepkg.EventStepQueued},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				f := newRunFixture(t)
				authoriseTicket(t, f.store, f.ticket.URL, "hash-1", testAt)
				if err := f.store.ApplyLaunches(t.Context(), testAt); err != nil {
					t.Fatalf("ApplyLaunches(): %v", err)
				}
				var launchID int64
				pool := cctest.Pool(f.store)
				if err := pool.QueryRow(t.Context(), `SELECT launch_id FROM launch_tickets`).Scan(&launchID); err != nil {
					t.Fatalf("select launch_id: %v", err)
				}
				runID, _, err := f.store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
					Ticket: f.ticket.URL, Kind: "agent", BaselineSHA: f.baseline, PromptHash: "hash-1",
					Workflow: defaultRef, Step: "implement", LaunchID: launchID, Round: 2,
				})
				if err != nil {
					t.Fatalf("InsertSessionRunSkeleton(): %v", err)
				}
				spawn := storepkg.Spawn{RunID: runID, Pgid: 999, StartedAt: testAt, LogPath: "/state/runs/1.jsonl"}
				if err := f.store.RecordSpawn(t.Context(), spawn); err != nil {
					t.Fatalf("RecordSpawn(): %v", err)
				}
				if tt.commit {
					gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "agent work")
				}
				fake := &runnertest.Runner{}
				fake.Exit(999, 0)
				f.tick(t, f.worktreeObs(), fake)

				var verdict string
				var round int
				var gotLaunch int64
				row := pool.QueryRow(t.Context(), `SELECT verdict, round, launch_id FROM runs WHERE id = $1`, int64(runID))
				if err := row.Scan(&verdict, &round, &gotLaunch); err != nil {
					t.Fatalf("select run %d: %v", runID, err)
				}
				if verdict != tt.wantVerdict || round != 2 || gotLaunch != launchID {
					t.Errorf("run = verdict %q round %d launch %d, want %q, 2, %d",
						verdict, round, gotLaunch, tt.wantVerdict, launchID)
				}
				if got := len(reconciletest.Events(t, f.store, tt.wantEvent)); got != 1 {
					t.Errorf("%s events = %d, want 1", tt.wantEvent, got)
				}
			})
		}
	})

	t.Run("follows the verdict a routed step reports", func(t *testing.T) {
		t.Parallel()
		const doc = `apiVersion: ccx/v2
kind: Factory
name: routed
steps:
  - name: review
    prompt: review.md
    judges: change
    verdicts:
      - {name: clean, to: done}
      - {name: findings, to: park}
`
		tests := []struct {
			name, result, wantVerdict string
			wantEvent                 storepkg.EventKind
		}{
			{
				name: "a listed verdict takes its route", result: `ok\nVERDICT: clean`,
				wantVerdict: "clean", wantEvent: storepkg.EventFactoryDone,
			},
			{name: "a missing verdict parks", result: `ok`, wantEvent: storepkg.EventFactoryParked},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				f := newRunFixture(t)
				pool := cctest.Pool(f.store)
				registry := factory.New(pool, time.Now)
				applied, err := registry.Apply(t.Context(), factory.ApplyInput{
					Document: []byte(doc), Prompts: map[string][]byte{"review.md": []byte("Review.")},
				})
				if err != nil {
					t.Fatalf("Apply(): %v", err)
				}
				ref := workflow.Ref{Name: applied.Name, Revision: applied.Revision}
				launch := storepkg.LaunchRequest{
					Ticket: f.ticket.URL, PromptHash: applied.Hash, Group: "g", Workflow: ref, At: testAt,
				}
				if err := f.store.QueueLaunch(t.Context(), launch); err != nil {
					t.Fatalf("QueueLaunch(): %v", err)
				}
				if err := f.store.ApplyLaunches(t.Context(), testAt); err != nil {
					t.Fatalf("ApplyLaunches(): %v", err)
				}
				var launchID int64
				if err := pool.QueryRow(t.Context(), `SELECT launch_id FROM launch_tickets`).Scan(&launchID); err != nil {
					t.Fatalf("select launch_id: %v", err)
				}
				runID, _, err := f.store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
					Ticket: f.ticket.URL, Kind: "agent", BaselineSHA: f.baseline, PromptHash: "hash-1",
					Workflow: ref, Step: "review", LaunchID: launchID,
				})
				if err != nil {
					t.Fatalf("InsertSessionRunSkeleton(): %v", err)
				}
				spawn := storepkg.Spawn{
					RunID: runID, Pgid: 999, StartedAt: testAt,
					LogPath: writeLog(t, `{"type":"result","result":"`+tt.result+`"}`+"\n"),
				}
				if err := f.store.RecordSpawn(t.Context(), spawn); err != nil {
					t.Fatalf("RecordSpawn(): %v", err)
				}
				fake := &runnertest.Runner{}
				fake.Exit(999, 0)
				f.tick(t, f.worktreeObs(), fake, func(d *loop.Deps) {
					d.Reconcile = reconcile.New(f.store, usage.New(pool, nil), d.Config, registry)
				})

				var verdict string
				row := pool.QueryRow(t.Context(), `SELECT COALESCE(verdict, '') FROM runs WHERE id = $1`, int64(runID))
				if err := row.Scan(&verdict); err != nil {
					t.Fatalf("select run %d: %v", runID, err)
				}
				if verdict != tt.wantVerdict {
					t.Errorf("verdict = %q, want %q", verdict, tt.wantVerdict)
				}
				if got := len(reconciletest.Events(t, f.store, tt.wantEvent)); got != 1 {
					t.Errorf("%s events = %d, want 1", tt.wantEvent, got)
				}
			})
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
		got := map[spend.Window]float64{}
		for _, reading := range runs[0].Readings {
			got[reading.Window] = reading.Utilization
		}
		want := map[spend.Window]float64{spend.FiveHour: 0.05, spend.SevenDay: 0.19}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("usage.RecordRun readings utilization mismatch (-want +got):\n%s", diff)
		}
	})

	disposeKilledRun := func(
		t *testing.T, log string,
	) (cost map[spend.Window]float64, readings []spend.Reading) {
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

	t.Run("a killed run with an unsettled log records its requests' weight", func(t *testing.T) {
		t.Parallel()
		cost, readings := disposeKilledRun(t, killedRunAssistantLine+
			`{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{`+
			`"five_hour":{"utilization":0.05,"resetsAt":1787665200}}}}`+"\n"+`{"type":"result","total_cost_usd":`)

		want := spend.WeightOf(spend.Request{Model: "claude-sonnet-5", Input: 12, Output: 8})
		if cost[spend.FiveHour] != want {
			t.Errorf("CCCostUSD()[five_hour] = %v, want %v", cost[spend.FiveHour], want)
		}
		if len(readings) != 1 || readings[0].Window != spend.FiveHour || readings[0].Utilization != 0.05 {
			t.Errorf("usage.RecordRun readings = %+v, want one five_hour reading at 0.05", readings)
		}
	})

	t.Run("a killed run whose log settled records its settled weight, not total_cost_usd", func(t *testing.T) {
		t.Parallel()
		cost, _ := disposeKilledRun(t, killedRunAssistantLine+killedRunResultLine)

		want := spend.WeightOf(spend.Request{Model: "claude-sonnet-5", Input: 100, Output: 20})
		if cost[spend.FiveHour] != want {
			t.Errorf("CCCostUSD()[five_hour] = %v, want %v", cost[spend.FiveHour], want)
		}
	})
}
