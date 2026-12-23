package view

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
)

func TestNewWorkflowPreview(t *testing.T) {
	t.Parallel()
	current := workflow.Workflow{
		Ref:   workflow.Ref{Name: "w", Revision: 3},
		Steps: []workflow.Step{{Name: "implement"}},
	}
	next := workflow.Workflow{
		Ref:          workflow.Ref{Name: "w"},
		MaxFixRounds: 1,
		OnFailure:    option.Some(workflow.StepName("fix")),
		Messages:     "implement",
		Steps: []workflow.Step{
			{Name: "implement", Resumes: true},
			{Name: "fix", Model: "haiku", Tools: []string{"Read"}, Writes: true},
		},
	}

	t.Run("diffs against the current revision", func(t *testing.T) {
		t.Parallel()
		got := NewWorkflowPreview(factory.Previewed{Next: next, Current: current, HasCurrent: true})
		if got.Revision != 3 {
			t.Errorf("Revision = %d, want 3", got.Revision)
		}
		var carries []string
		for _, e := range got.Events {
			carries = append(carries, e.Name+" "+e.CarriesOn)
		}
		want := []string{"conflicts implement", "redCI fix", "reviewComments implement", "messages implement"}
		if diff := cmp.Diff(want, carries); diff != "" || got.MaxFixRounds != option.Some(1) {
			t.Errorf("MaxFixRounds = %v, Events mismatch (-want +got):\n%s", got.MaxFixRounds, diff)
		}
		if !got.Steps[0].Resumes {
			t.Errorf("Steps[0].Resumes = false, want true")
		}
		wantDiff := "- maxFixRounds: 0\n" +
			"- onFailure: \n" +
			"- messages: \n" +
			"- step implement command= model= tools= writes=false resumes=false\n" +
			"+ maxFixRounds: 1\n" +
			"+ onFailure: fix\n" +
			"+ messages: implement\n" +
			"+ step implement command= model= tools= writes=false resumes=true\n" +
			"+ step fix command= model=haiku tools=Read writes=true resumes=false"
		if diff := cmp.Diff(wantDiff, got.Diff); diff != "" {
			t.Errorf("Diff mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a factory shows judges, routes and events", func(t *testing.T) {
		t.Parallel()
		routed := workflow.Workflow{
			Ref: workflow.Ref{Name: "w"}, Format: workflow.FormatRoutes,
			Steps: []workflow.Step{{Name: "check", Judges: workflow.JudgesCommit, Routes: []workflow.Route{
				{Verdict: "passed", Kind: workflow.RouteDone},
				{Verdict: "failed", Kind: workflow.RouteStep, Step: "check", Commits: true},
			}}},
			Events: []workflow.Step{
				{Name: workflow.EventRedCI, Model: "sonnet", Effort: option.Some(workflow.EffortMax), Routes: []workflow.Route{
					{Verdict: "fixed", Kind: workflow.RouteDone},
				}},
				{Name: workflow.EventMessages, Routes: []workflow.Route{{Kind: workflow.RouteStep, Step: "check"}}},
			},
		}
		got := NewWorkflowPreview(factory.Previewed{Next: routed})
		wantRoutes := []RouteView{{Verdict: "passed", To: "done"}, {Verdict: "failed", To: "check", Commits: true}}
		if diff := cmp.Diff(wantRoutes, got.Steps[0].Routes); diff != "" || got.Steps[0].Judges != "commit" {
			t.Errorf("Steps[0] = judges %q, routes mismatch (-want +got):\n%s", got.Steps[0].Judges, diff)
		}
		wantEvents := []WorkflowEventView{
			{Name: "conflicts", CarriesOn: "park", Step: option.None[WorkflowStepView]()},
			{Name: "redCI", Step: option.Some(WorkflowStepView{
				Name: "redCI", Model: "sonnet", Effort: "max", Tools: []string{},
				Routes: []RouteView{{Verdict: "fixed", To: "done"}},
			})},
			{Name: "reviewComments", CarriesOn: "park", Step: option.None[WorkflowStepView]()},
			{Name: "messages", CarriesOn: "check", Step: option.None[WorkflowStepView]()},
		}
		if diff := cmp.Diff(wantEvents, got.Events, cmp.AllowUnexported(option.Option[WorkflowStepView]{})); diff != "" {
			t.Errorf("Events mismatch (-want +got):\n%s", diff)
		}
		wantDiff := "+ maxFixRounds: 0\n" +
			"+ step check command= model= tools= resumes=false judges=commit\n" +
			"+   route passed -> done\n+   route failed -> check commits\n" +
			"+ event redCI command= model=sonnet effort=max tools= resumes=false judges=\n" +
			"+   route fixed -> done\n+ event messages -> check"
		if diff := cmp.Diff(wantDiff, got.Diff); diff != "" {
			t.Errorf("Diff mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a planner shows its steps and has no rules or events", func(t *testing.T) {
		t.Parallel()
		planner := workflow.Workflow{
			Ref: workflow.Ref{Name: "p"}, Format: workflow.FormatRoutes,
			Planner: []workflow.Step{{Name: "to-plan", Model: "opus"}},
		}
		got := NewWorkflowPreview(factory.Previewed{Next: planner})
		if len(got.Steps) != 1 || got.Steps[0].Name != "to-plan" || len(got.Events) != 0 || got.MaxFixRounds.IsSome() {
			t.Errorf("preview = %+v, want the one planner step, no events and no fix rounds", got)
		}
		if want := "+ step to-plan command= model=opus tools= resumes=false judges="; got.Diff != want {
			t.Errorf("Diff = %q, want %q", got.Diff, want)
		}
	})

	t.Run("a new workflow is all additions at revision 0", func(t *testing.T) {
		t.Parallel()
		got := NewWorkflowPreview(factory.Previewed{Next: next})
		if got.Revision != 0 || len(got.Steps) != 2 {
			t.Errorf("preview = revision %d, %d steps, want 0 and 2", got.Revision, len(got.Steps))
		}
		if got.Diff[:2] != "+ " {
			t.Errorf("Diff starts %q, want an addition", got.Diff[:2])
		}
	})
}
