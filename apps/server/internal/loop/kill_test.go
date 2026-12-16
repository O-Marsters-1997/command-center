package loop_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestKill(t *testing.T) {
	t.Parallel()

	killLiveRun := func(t *testing.T, v storepkg.VerbRequest) (*runFixture, *runnertest.Runner) {
		t.Helper()
		f := newRunFixture(t)
		f.spawn(t, 4242, f.baseline, "/state/runs/1.jsonl")
		v.Ticket = f.ticket.URL
		v.Verb = "kill"
		reconciletest.Verb(t, f.store, v)
		fake := &runnertest.Runner{}
		fake.Run(4242)
		f.tick(t, f.worktreeObs(), fake)
		return f, fake
	}
	pendingKills := func(t *testing.T, f *runFixture) []derive.Intent {
		t.Helper()
		pending, err := f.store.PendingIntents(t.Context(), "kill")
		if err != nil {
			t.Fatalf("PendingVerbIntents(kill): %v", err)
		}
		return pending
	}

	t.Run("cancels a live run and disposes it in the same tick", func(t *testing.T) {
		t.Parallel()
		f, fake := killLiveRun(t, storepkg.VerbRequest{At: testAt.Add(time.Second)})

		if diff := cmp.Diff([]int{4242}, fake.Canceled()); diff != "" {
			t.Errorf("canceled mismatch (-want +got):\n%s", diff)
		}
		if pending := pendingKills(t, f); len(pending) != 0 {
			t.Errorf("PendingVerbIntents(kill) = %+v, want none", pending)
		}
		if got := f.latest(t); got.Outcome.IsNone() || got.ExitCode != option.Some(143) {
			t.Errorf("killed run = outcome %v, exit %v, want disposed with exit 143 in the same tick", got.Outcome, got.ExitCode)
		}
	})

	t.Run("an intent still held is left alone", func(t *testing.T) {
		t.Parallel()
		f, fake := killLiveRun(t, storepkg.VerbRequest{At: testAt, HoldUntil: testAt.Add(time.Minute)})

		if got := fake.Canceled(); len(got) != 0 {
			t.Errorf("canceled = %v, want none", got)
		}
		if pending := pendingKills(t, f); len(pending) != 1 {
			t.Errorf("PendingVerbIntents(kill) = %+v, want 1", pending)
		}
	})

	t.Run("an intent whose hold has passed is consumed", func(t *testing.T) {
		t.Parallel()
		f, fake := killLiveRun(t, storepkg.VerbRequest{At: testAt, HoldUntil: testAt.Add(10 * time.Second)})

		if diff := cmp.Diff([]int{4242}, fake.Canceled()); diff != "" {
			t.Errorf("canceled mismatch (-want +got):\n%s", diff)
		}
		if pending := pendingKills(t, f); len(pending) != 0 {
			t.Errorf("PendingVerbIntents(kill) = %+v, want none", pending)
		}
	})
}

func TestKillOverdue(t *testing.T) {
	t.Parallel()

	f := newLoopFixture(t)
	url := f.Tickets[0].URL
	launch := storepkg.LaunchRequest{Ticket: url, PromptHash: factoryHash("v1"), Group: "g", At: testAt, Workflow: v1Ref}
	if err := f.Store.QueueLaunch(t.Context(), launch); err != nil {
		t.Fatalf("QueueLaunchIntent(%q): %v", url, err)
	}
	obs := derive.Observation{
		Settings:  map[string]derive.RepoSettings{"repo": {VerifyCommand: []string{"just", "test"}}},
		Worktrees: map[derive.BranchRef]string{},
	}
	clock := newManualClock(testAt)
	lp := newLoop(f.Store, observing(obs), clock, f.Cfg, f.WS, f.Fake, loop.WithForge(f.Forge))

	runOnce(t, lp)
	if got := f.Latest(t)[url].Kind; got != derive.RunKindCommand {
		t.Fatalf("first run kind = %q, want %q", got, derive.RunKindCommand)
	}

	clock.Advance(derive.CommandDeadline)
	runOnce(t, lp)
	if got := f.Fake.Canceled(); len(got) != 0 {
		t.Errorf("canceled at the deadline = %v, want none", got)
	}

	clock.Advance(time.Second)
	runOnce(t, lp)
	if got := len(f.Fake.Canceled()); got != 1 {
		t.Errorf("canceled past the deadline = %d runs, want 1", got)
	}
	if got := f.Latest(t)[url].Outcome; got.IsSome() {
		t.Errorf("killed run outcome = %v, want none until the following pass", got)
	}

	runOnce(t, lp)
	if got := f.Latest(t)[url].Outcome; got != option.Some(derive.OutcomeFailed) {
		t.Errorf("killed run outcome on the following pass = %v, want failed", got)
	}
}
