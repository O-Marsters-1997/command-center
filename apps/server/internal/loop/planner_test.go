package loop_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/usagetest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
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
			if err := factory.New(cctest.Pool(f.Store), time.Now).ApplyBuiltins(t.Context()); err != nil {
				t.Fatalf("ApplyBuiltins() = %v", err)
			}
			rec := reconcile.New(f.Store, noSpend{}, f.Cfg, reconciletest.BuiltinSource())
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

func TestLoop_RunOnce_plannerStepEffort(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, withTickets())
	if err := factory.New(cctest.Pool(f.Store), time.Now).ApplyBuiltins(t.Context()); err != nil {
		t.Fatalf("ApplyBuiltins() = %v", err)
	}
	workflows := reconciletest.Workflows(t)
	planner := workflows[config.DefaultPlanner]
	planner.Planner = slices.Clone(planner.Planner)
	planner.Planner[0].Effort = option.Some(workflow.EffortHigh)
	workflows[config.DefaultPlanner] = planner
	rec := reconcile.New(f.Store, noSpend{}, f.Cfg, reconcile.StaticWorkflows(workflows))
	f.Loop = newLoop(f.Store, noOpObserve, fixedClock(testAt), f.Cfg, f.WS, f.Fake,
		loop.WithForge(f.Forge), loop.WithReconcile(rec))
	if _, _, err := rec.StartPlan(t.Context(), "feat", "spec.md", "build it", "", testAt); err != nil {
		t.Fatalf("StartPlan() = %v", err)
	}

	f.Tick(t)

	spawns := f.Fake.Spawns()
	if len(spawns) != 1 {
		t.Fatalf("spawns = %d, want 1", len(spawns))
	}
	if got := spawns[0].Effort.UnwrapOr(""); got != runner.Effort(workflow.EffortHigh) {
		t.Errorf("planner step effort = %q, want high", got)
	}
}

func TestLoop_RunOnce_plannerRetriesAStepThatNeverStarted(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, withTickets())
	if err := factory.New(cctest.Pool(f.Store), time.Now).ApplyBuiltins(t.Context()); err != nil {
		t.Fatalf("ApplyBuiltins() = %v", err)
	}
	rec := reconcile.New(f.Store, noSpend{}, f.Cfg, reconciletest.BuiltinSource())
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

func TestLoop_RunOnce_requestPlanChanges(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t, withTickets())
	if err := factory.New(cctest.Pool(f.Store), time.Now).ApplyBuiltins(t.Context()); err != nil {
		t.Fatalf("ApplyBuiltins() = %v", err)
	}
	rec := reconcile.New(f.Store, noSpend{}, f.Cfg, reconciletest.BuiltinSource())
	id, _, err := rec.StartPlan(t.Context(), "feat", "spec.md", "build it", "", testAt)
	if err != nil {
		t.Fatalf("StartPlan() = %v", err)
	}
	var file workflow.PlanFile
	if err := json.Unmarshal([]byte(validPlanFile), &file); err != nil {
		t.Fatalf("decode plan file: %v", err)
	}
	if err := f.Store.ProposePlan(t.Context(), id, file); err != nil {
		t.Fatalf("ProposePlan() = %v", err)
	}
	reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
		Ticket: "feat", Verb: "request-plan-changes", Payload: "split b in two", At: testAt,
	})

	f.Tick(t)

	got, err := f.Store.LatestPlan(t.Context(), "feat")
	if err != nil {
		t.Fatalf("LatestPlan() = %v", err)
	}
	if got.Version != 2 || got.State != workflow.PlanPlanning {
		t.Errorf("latest plan = v%d %s, want v2 planning", got.Version, got.State)
	}
	if !strings.Contains(got.Spec, "split b in two") || !strings.Contains(got.Spec, `"key": "a"`) {
		t.Errorf("spec = %q, want it to carry the note and the previous plan", got.Spec)
	}
	versions, err := f.Store.PlanVersions(t.Context(), "feat")
	if err != nil || len(versions) != 2 || !slices.ContainsFunc(versions, func(v storepkg.PlanVersion) bool {
		return v.Version == 1 && v.State == workflow.PlanDiscarded
	}) {
		t.Errorf("PlanVersions() = %v, %v, want version 1 discarded", versions, err)
	}
}

func planKeys(p storepkg.Plan) []string {
	var keys []string
	for _, tk := range p.File.Tickets {
		keys = append(keys, tk.Key)
	}
	return keys
}

func TestLoop_RunOnce_plannerRunSpend(t *testing.T) {
	t.Parallel()
	recorder := &usagetest.Recorder{}
	f := newLoopFixture(t, withTickets(), withUsage(recorder))
	if err := factory.New(cctest.Pool(f.Store), time.Now).ApplyBuiltins(t.Context()); err != nil {
		t.Fatalf("ApplyBuiltins() = %v", err)
	}
	rec := reconcile.New(f.Store, noSpend{}, f.Cfg, reconciletest.BuiltinSource())
	if _, _, err := rec.StartPlan(t.Context(), "feat", "spec.md", "build it", "", testAt); err != nil {
		t.Fatalf("StartPlan() = %v", err)
	}

	f.Tick(t)
	log := killedRunAssistantLine + `{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{` +
		`"five_hour":{"utilization":0.05,"resetsAt":1787665200}}}}` + "\n" + killedRunResultLine
	if err := os.WriteFile(f.Fake.Spawns()[0].LogFile.Name(), []byte(log), 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}
	f.Fake.Exit(1, 0)
	f.Tick(t)

	var cost float64
	row := cctest.Pool(f.Store).QueryRow(t.Context(), `SELECT cost_usd FROM runs ORDER BY id LIMIT 1`)
	if err := row.Scan(&cost); err != nil {
		t.Fatalf("select cost: %v", err)
	}
	if want := spend.WeightOf(spend.Request{Model: "claude-sonnet-5", Input: 100, Output: 20}); cost != want {
		t.Errorf("plan run cost = %v, want %v", cost, want)
	}
	runs := recorder.Runs()
	if len(runs) != 1 || len(runs[0].Readings) != 1 || runs[0].Readings[0].Window != spend.FiveHour {
		t.Errorf("usage.RecordRun calls = %+v, want one with a five_hour reading", runs)
	}
}
