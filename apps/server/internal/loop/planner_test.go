package loop_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

const validPlanFile = `{"tickets":[
  {"key":"a","repo":"o/r","title":"first","body":"b","blocked_by":[]},
  {"key":"b","repo":"o/r","title":"second","body":"b","blocked_by":["a"]}]}`

const cyclicPlanFile = `{"tickets":[
  {"key":"a","repo":"o/r","title":"first","body":"b","blocked_by":["b"]},
  {"key":"b","repo":"o/r","title":"second","body":"b","blocked_by":["a"]}]}`

func TestLoop_RunOnce_plannerRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		planFile   string
		lastExit   int
		wantState  workflow.PlanState
		wantReason string
	}{
		{name: "valid plan is proposed", planFile: validPlanFile, wantState: workflow.PlanProposed},
		{
			name: "plan with a blocking cycle is refused", planFile: cyclicPlanFile,
			wantState: workflow.PlanRefused, wantReason: "cycle",
		},
		{
			name: "unknown field is refused", planFile: `{"tickets":[],"extra":1}`,
			wantState: workflow.PlanRefused, wantReason: "plan schema",
		},
		{name: "no plan file is refused", wantState: workflow.PlanRefused, wantReason: "wrote no plan.json"},
		{
			name: "failing step is refused", planFile: validPlanFile, lastExit: 1,
			wantState: workflow.PlanRefused, wantReason: "exited with code 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newLoopFixture(t, withTickets())
			if err := factory.New(cctest.Pool(f.Store)).ApplyBuiltins(t.Context()); err != nil {
				t.Fatalf("ApplyBuiltins() = %v", err)
			}
			rec := reconcile.New(f.Store, noSpend{}, f.Cfg, nil)
			if _, _, err := rec.StartPlan(t.Context(), "feat", "spec.md", "build it", "", testAt); err != nil {
				t.Fatalf("StartPlan() = %v", err)
			}

			f.Tick(t)
			spawns := f.Fake.Spawns()
			if len(spawns) != 1 {
				t.Fatalf("spawns after first tick = %d, want 1", len(spawns))
			}
			spec, err := os.ReadFile(filepath.Join(spawns[0].WorktreePath, "spec.md"))
			if err != nil || string(spec) != "build it" {
				t.Fatalf("spec.md = %q, %v, want the spec", spec, err)
			}

			f.Fake.Exit(1, 0)
			f.Tick(t)
			spawns = f.Fake.Spawns()
			if len(spawns) != 2 {
				t.Fatalf("spawns after first step exits = %d, want 2", len(spawns))
			}
			if tt.planFile != "" {
				if err := os.WriteFile(filepath.Join(spawns[1].WorktreePath, "plan.json"), []byte(tt.planFile), 0o600); err != nil {
					t.Fatalf("write plan.json: %v", err)
				}
			}
			f.Fake.Exit(2, tt.lastExit)
			f.Tick(t)

			got, err := f.Store.LatestPlan(t.Context(), "feat")
			if err != nil {
				t.Fatalf("LatestPlan() = %v", err)
			}
			if got.State != tt.wantState {
				t.Errorf("plan state = %s, want %s (refusal %q)", got.State, tt.wantState, got.Refusal)
			}
			if !strings.Contains(got.Refusal, tt.wantReason) {
				t.Errorf("plan refusal = %q, want it to contain %q", got.Refusal, tt.wantReason)
			}
			if tt.wantState == workflow.PlanProposed {
				if diff := cmp.Diff([]string{"a", "b"}, planKeys(got)); diff != "" {
					t.Errorf("proposed plan keys mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestLoop_RunOnce_plannerRetriesAStepThatNeverStarted(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, withTickets())
	if err := factory.New(cctest.Pool(f.Store)).ApplyBuiltins(t.Context()); err != nil {
		t.Fatalf("ApplyBuiltins() = %v", err)
	}
	rec := reconcile.New(f.Store, noSpend{}, f.Cfg, nil)
	if _, _, err := rec.StartPlan(t.Context(), "feat", "spec.md", "build it", "", testAt); err != nil {
		t.Fatalf("StartPlan() = %v", err)
	}
	jobs, err := rec.PlanJobs(t.Context())
	if err != nil || len(jobs) != 1 {
		t.Fatalf("PlanJobs() = %d jobs, %v, want 1", len(jobs), err)
	}
	job := jobs[0]
	if _, err := rec.InsertPlanRun(t.Context(), job.ID, job.Planner[0].Name, reconcile.WorkflowRef{
		Name: job.Workflow, Revision: job.WorkflowRevision,
	}); err != nil {
		t.Fatalf("InsertPlanRun() = %v", err)
	}

	f.Tick(t)

	if got := len(f.Fake.Spawns()); got != 1 {
		t.Errorf("spawns = %d, want the first step started again once", got)
	}
	got, err := f.Store.LatestPlan(t.Context(), "feat")
	if err != nil || got.State != workflow.PlanPlanning {
		t.Errorf("LatestPlan() = %s, %v, want the plan still planning", got.State, err)
	}
}

func planKeys(p storepkg.Plan) []string {
	var keys []string
	for _, tk := range p.File.Tickets {
		keys = append(keys, tk.Key)
	}
	return keys
}
