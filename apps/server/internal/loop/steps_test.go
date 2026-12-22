package loop_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

var v1Ref = reconcile.WorkflowRef{Name: "v1", Revision: 1}

func TestWorkflowPass(t *testing.T) {
	t.Parallel()

	f := newLoopFixture(t)
	url := f.Tickets[0].URL
	launch := storepkg.LaunchRequest{Ticket: url, PromptHash: factoryHash("v1"), Group: "g", At: testAt, Workflow: v1Ref}
	if err := f.Store.QueueLaunch(t.Context(), launch); err != nil {
		t.Fatalf("QueueLaunchIntent(%q): %v", url, err)
	}
	verify := []string{"just", "test"}
	obs := derive.Observation{
		Settings:  map[string]derive.RepoSettings{"repo": {VerifyCommand: verify}},
		Worktrees: map[derive.BranchRef]string{},
	}
	lp := newLoop(f.Store, observing(obs), fixedClock(testAt), f.Cfg, f.WS, f.Fake,
		loop.WithForge(f.Forge))
	tick := func(t *testing.T) {
		t.Helper()
		runOnce(t, lp)
	}
	finish := func(t *testing.T, exit int, result string) {
		t.Helper()
		runs := len(f.Fake.Spawns())
		f.Fake.Exit(runs, exit)
		if result == "" {
			return
		}
		path := filepath.Join(f.WS.RunsDir, fmt.Sprintf("%d.jsonl", runs))
		line := fmt.Sprintf("{\"type\":\"result\",\"result\":%q}\n", result)
		if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}
	lastSpawn := func(t *testing.T, wantSpawns int) runner.SpawnConfig {
		t.Helper()
		spawns := f.Fake.Spawns()
		if len(spawns) != wantSpawns {
			t.Fatalf("spawns = %d, want %d", len(spawns), wantSpawns)
		}
		return spawns[wantSpawns-1]
	}

	tick(t)
	setup := lastSpawn(t, 1)
	if !slices.Equal(setup.AgentCommand, verify) {
		t.Errorf("setup spawned %v, want the repo's verify command %v", setup.AgentCommand, verify)
	}
	obs.Worktrees[branchRef("repo", "cc-1")] = setup.WorktreePath

	finish(t, 0, "")
	tick(t)
	read := lastSpawn(t, 2)
	if read.Model != "haiku" || !slices.Equal(read.Tools, []string{"Read", "Grep", "Glob"}) {
		t.Errorf("read spawned with model %q tools %v, want haiku and Read Grep Glob", read.Model, read.Tools)
	}

	finish(t, 0, "FILES: a.go")
	tick(t)
	implement := lastSpawn(t, 3)
	if implement.Model != "sonnet" || !strings.Contains(implement.Prompt, "FILES: a.go") {
		t.Errorf("implement model %q prompt %q, want sonnet and the read handoff", implement.Model, implement.Prompt)
	}

	gittest.Commit(t, setup.WorktreePath, "a.go", "package a\n")
	finish(t, 0, "")
	tick(t)
	lastSpawn(t, 4)

	checkLog := filepath.Join(f.WS.RunsDir, "4.jsonl")
	if err := os.WriteFile(checkLog, []byte("build broke: undefined x\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(check log): %v", err)
	}
	f.Fake.Exit(4, 1)
	tick(t)
	fix := lastSpawn(t, 5)
	if !slices.Equal(fix.Tools, []string{"Read", "Edit", "Bash"}) {
		t.Errorf("fix tools = %v, want Read Edit Bash", fix.Tools)
	}

	gittest.Commit(t, setup.WorktreePath, "b.go", "package b\n")
	finish(t, 0, "")
	tick(t)
	lastSpawn(t, 6)

	f.Fake.Exit(6, 0)
	tick(t)
	lastSpawn(t, 7)

	finish(t, 0, "CLEAN: nothing to change")
	tick(t)
	pr := lastSpawn(t, 8)
	if !slices.Equal(pr.Tools, []string{"Read"}) {
		t.Errorf("pr tools = %v, want Read", pr.Tools)
	}

	finish(t, 0, "Add a and b\n\nAdds a.go and b.go.")
	tick(t)
	latest := f.Latest(t)[url]
	if latest.Step != "pr" || latest.Outcome != option.Some(derive.OutcomePush) {
		t.Errorf("latest run = step %q outcome %v, want pr push", latest.Step, latest.Outcome)
	}
	creates := f.Forge.Calls("CreatePR")
	if len(creates) != 1 || creates[0].Title != "Add a and b" || creates[0].Body != "Adds a.go and b.go." {
		t.Errorf("CreatePR calls = %+v, want one titled and bodied from the pr handoff", creates)
	}
	passes, err := f.Store.PassRuns(t.Context())
	if err != nil {
		t.Fatalf("PassRuns(): %v", err)
	}
	round := reconcile.Cause{Kind: workflow.CauseRound, Step: "check", Verdict: reconcile.VerdictFailed}
	for _, i := range []int{4, 5} {
		if run := passes[derive.TicketURL(url)][i]; run.Cause != round {
			t.Errorf("run %d (%s) cause = %+v, want %+v", i+1, run.Step, run.Cause, round)
		}
	}

	reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
		Ticket: url, Verb: derive.VerbFollowUp, Payload: "rename b", At: testAt,
	})
	tick(t)
	runs, err := f.Store.TraceRuns(t.Context(), url)
	if err != nil {
		t.Fatalf("TraceRuns(): %v", err)
	}
	first, last := runs[0], runs[len(runs)-1]
	if last.Cause.Kind != workflow.CauseInput || last.LaunchID != first.LaunchID {
		t.Errorf("follow-up cause %q launch %d, want input on launch %d", last.Cause.Kind, last.LaunchID, first.LaunchID)
	}
}

func TestWorkflowPass_skipsCommandStepsWithoutACommand(t *testing.T) {
	t.Parallel()

	f := newLoopFixture(t)
	url := f.Tickets[0].URL
	launch := storepkg.LaunchRequest{Ticket: url, PromptHash: factoryHash("v1"), Group: "g", At: testAt, Workflow: v1Ref}
	if err := f.Store.QueueLaunch(t.Context(), launch); err != nil {
		t.Fatalf("QueueLaunch(%q): %v", url, err)
	}
	obs := derive.Observation{Worktrees: map[derive.BranchRef]string{}}
	lp := newLoop(f.Store, observing(obs), fixedClock(testAt), f.Cfg, f.WS, f.Fake, loop.WithForge(f.Forge))

	runOnce(t, lp)

	if spawns := f.Fake.Spawns(); len(spawns) != 0 {
		t.Fatalf("spawns = %d, want none for a setup step with no command", len(spawns))
	}
	passes, err := f.Store.PassRuns(t.Context())
	if err != nil {
		t.Fatalf("PassRuns: %v", err)
	}
	first := passes[derive.TicketURL(url)][0]
	if first.Step != "setup" || !first.Evidence.Skipped || first.Evidence.ExitCode != option.Some(0) {
		t.Errorf("first run = %+v, want a skipped setup with exit 0", first)
	}
}

func TestWorkflowPass_v0(t *testing.T) {
	t.Parallel()

	run := func(t *testing.T, verify []string, checkExit int, commit bool) *loopFixture {
		t.Helper()
		f := newLoopFixture(t)
		url := f.Tickets[0].URL
		launch := storepkg.LaunchRequest{
			Ticket:     url,
			PromptHash: factoryHash("v0"),
			Group:      "g",
			At:         testAt,
			Workflow:   reconcile.WorkflowRef{Name: "v0", Revision: 1},
		}
		if err := f.Store.QueueLaunch(t.Context(), launch); err != nil {
			t.Fatalf("QueueLaunch(%q): %v", url, err)
		}
		obs := derive.Observation{
			Settings:  map[string]derive.RepoSettings{"repo": {VerifyCommand: verify}},
			Worktrees: map[derive.BranchRef]string{},
		}
		lp := newLoop(f.Store, observing(obs), fixedClock(testAt), f.Cfg, f.WS, f.Fake, loop.WithForge(f.Forge))

		runOnce(t, lp)
		implement := f.Fake.Spawns()[0]
		obs.Worktrees[branchRef("repo", "cc-1")] = implement.WorktreePath
		if commit {
			gittest.Commit(t, implement.WorktreePath, "a.go", "package a\n")
		}
		f.Fake.Exit(1, 0)
		runOnce(t, lp)
		if len(verify) > 0 {
			f.Fake.Exit(2, checkExit)
			runOnce(t, lp)
		}
		return f
	}

	t.Run("no verify command records the check skipped", func(t *testing.T) {
		t.Parallel()
		f := run(t, nil, 0, true)
		if got := len(f.Fake.Spawns()); got != 1 {
			t.Errorf("spawns = %d, want only the implement step", got)
		}
		passes, err := f.Store.PassRuns(t.Context())
		if err != nil {
			t.Fatalf("PassRuns: %v", err)
		}
		runs := passes[derive.TicketURL(f.Tickets[0].URL)]
		last := runs[len(runs)-1]
		if last.Step != "check" || !last.Evidence.Skipped || last.Evidence.ExitCode != option.Some(0) {
			t.Errorf("last run = %+v, want a skipped check with exit 0", last)
		}
		if got := len(reconciletest.Events(t, f.Store, storepkg.EventFactoryDone)); got != 1 {
			t.Errorf("factory done events = %d, want 1", got)
		}
	})

	t.Run("a failing check parks the ticket", func(t *testing.T) {
		t.Parallel()
		f := run(t, []string{"false"}, 1, true)
		if got := len(reconciletest.Events(t, f.Store, storepkg.EventFactoryParked)); got != 1 {
			t.Errorf("factory parked events = %d, want 1", got)
		}
	})

	t.Run("a skipped check after no commits parks the ticket", func(t *testing.T) {
		t.Parallel()
		f := run(t, nil, 0, false)
		if got := len(reconciletest.Events(t, f.Store, storepkg.EventFactoryParked)); got != 1 {
			t.Errorf("factory parked events = %d, want 1", got)
		}
		if got := len(reconciletest.Events(t, f.Store, storepkg.EventFactoryDone)); got != 0 {
			t.Errorf("factory done events = %d, want 0", got)
		}
	})
}
