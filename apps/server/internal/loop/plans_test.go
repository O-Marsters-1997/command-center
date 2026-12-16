package loop_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker/trackertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

func proposedPlan(t *testing.T, store *storepkg.Store) {
	t.Helper()
	ctx := t.Context()
	pool := cctest.Pool(store)
	const seedWorkflow = `INSERT INTO workflows (name, revision) VALUES ('w', 1)
		ON CONFLICT (name) DO NOTHING`
	if _, err := pool.Exec(ctx, seedWorkflow); err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	const seedRevision = `INSERT INTO workflow_revisions (workflow, revision, hash, source, created_at)
		VALUES ('w', 1, 'h', 's', now())`
	if _, err := pool.Exec(ctx, seedRevision); err != nil {
		t.Fatalf("seed workflow revision: %v", err)
	}
	id, _, err := store.InsertPlan(ctx, storepkg.NewPlan{
		Feature: "project:x", SpecRef: "spec.md", Spec: "do x", Workflow: "w", WorkflowRevision: 1, At: testAt,
	})
	if err != nil {
		t.Fatalf("InsertPlan: %v", err)
	}
	file := workflow.PlanFile{Tickets: []workflow.PlannedTicket{
		{Key: "a", Repo: "acme/alpha", Title: "A", BlockedBy: []string{}},
		{Key: "b", Repo: "acme/alpha", Title: "B", BlockedBy: []string{"a"}},
	}}
	if err := store.ProposePlan(ctx, id, file); err != nil {
		t.Fatalf("ProposePlan: %v", err)
	}
}

func planLoop(store *storepkg.Store, src *trackertest.Source) *loop.Loop {
	resolve := trackertest.ByRemote(map[string]tracker.Source{"github.com/acme/alpha": src})
	return newLoopWithDeps(store, loop.Deps{
		Observe: noOpObserveIn, Clock: fixedClock(testAt), Config: config.Config{}, Workspace: config.Workspace{},
		Runner: runner.ProcessRunner{}, Repos: repos.New(cctest.Pool(store), resolve, nil, nil, nil),
	})
}

func TestPlanIntents(t *testing.T) {
	t.Parallel()

	t.Run("approve files the issues with their blockers and marks the plan filed", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		trackRepo(t, store, "alpha", "git@github.com:acme/alpha.git")
		proposedPlan(t, store)
		reconciletest.Verb(t, store, storepkg.VerbRequest{Ticket: "project:x", Verb: "approve-plan", At: testAt})
		src := &trackertest.Source{}

		runOnce(t, planLoop(store, src))

		wantIssues := []tracker.NewIssue{
			{Repo: "acme/alpha", Title: "A", Labels: []string{"project:x"}},
			{Repo: "acme/alpha", Title: "B", Labels: []string{"project:x"}},
		}
		if diff := cmp.Diff(wantIssues, src.Created); diff != "" {
			t.Errorf("created issues mismatch (-want +got):\n%s", diff)
		}
		wantBlocks := [][2]kernel.TicketURL{
			{"https://github.com/acme/alpha/issues/2", "https://github.com/acme/alpha/issues/1"},
		}
		if diff := cmp.Diff(wantBlocks, src.Blocks); diff != "" {
			t.Errorf("blocked-by links mismatch (-want +got):\n%s", diff)
		}
		plan, err := store.LatestPlan(t.Context(), "project:x")
		if err != nil || plan.State != workflow.PlanFiled {
			t.Errorf("LatestPlan() = %v, %v, want filed", plan.State, err)
		}
	})

	t.Run("discard files nothing", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		proposedPlan(t, store)
		reconciletest.Verb(t, store, storepkg.VerbRequest{Ticket: "project:x", Verb: "discard-plan", At: testAt})
		src := &trackertest.Source{}

		runOnce(t, planLoop(store, src))

		if len(src.Created) != 0 {
			t.Errorf("created issues = %+v, want none", src.Created)
		}
		plan, err := store.LatestPlan(t.Context(), "project:x")
		if err != nil || plan.State != workflow.PlanDiscarded {
			t.Errorf("LatestPlan() = %v, %v, want discarded", plan.State, err)
		}
	})
}
