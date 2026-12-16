package store_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func TestPlans(t *testing.T) {
	t.Parallel()

	s := openStore(t)
	ctx := t.Context()
	if err := s.SeedWorkflowRevision(ctx, "w", 1); err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	if _, err := s.LatestPlan(ctx, "project:x"); !errors.Is(err, storepkg.ErrNoPlan) {
		t.Fatalf("LatestPlan(empty) = %v, want ErrNoPlan", err)
	}

	newPlan := storepkg.NewPlan{Feature: "project:x", SpecRef: "spec.md", Spec: "do x", Workflow: "w", WorkflowRevision: 1, At: testNow}
	id1, v1, err := s.InsertPlan(ctx, newPlan)
	if err != nil || v1 != 1 {
		t.Fatalf("InsertPlan() = %d, %d, %v, want version 1", id1, v1, err)
	}
	file := workflow.PlanFile{Tickets: []workflow.PlannedTicket{{Key: "a", Repo: "o/r", Title: "A", BlockedBy: []string{}}}}
	if err := s.ProposePlan(ctx, id1, file); err != nil {
		t.Fatalf("ProposePlan: %v", err)
	}
	if err := s.DecidePlan(ctx, id1, workflow.PlanProposed, workflow.PlanApproved, testNow); err != nil {
		t.Fatalf("DecidePlan: %v", err)
	}
	if err := s.DecidePlan(ctx, id1, workflow.PlanProposed, workflow.PlanDiscarded, testNow); !errors.Is(err, storepkg.ErrPlanState) {
		t.Errorf("DecidePlan(approved plan from proposed) = %v, want ErrPlanState", err)
	}
	id2, v2, err := s.InsertPlan(ctx, newPlan)
	if err != nil || v2 != 2 {
		t.Fatalf("InsertPlan(second) = %d, %d, %v, want version 2", id2, v2, err)
	}
	if err := s.RefusePlan(ctx, id2, "cycle", testNow); err != nil {
		t.Fatalf("RefusePlan: %v", err)
	}

	got, err := s.LatestPlan(ctx, "project:x")
	if err != nil {
		t.Fatalf("LatestPlan: %v", err)
	}
	if got.Version != 2 || got.State != workflow.PlanRefused || got.Refusal != "cycle" {
		t.Errorf("LatestPlan() = v%d %s %q, want v2 refused cycle", got.Version, got.State, got.Refusal)
	}
	versions, err := s.PlanVersions(ctx, "project:x")
	if err != nil {
		t.Fatalf("PlanVersions: %v", err)
	}
	want := []storepkg.PlanVersion{{Version: 2, State: workflow.PlanRefused}, {Version: 1, State: workflow.PlanApproved}}
	if diff := cmp.Diff(want, versions); diff != "" {
		t.Errorf("PlanVersions() mismatch (-want +got):\n%s", diff)
	}
}
