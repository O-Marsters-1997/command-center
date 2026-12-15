package view

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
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
		Steps:        []workflow.Step{{Name: "implement"}, {Name: "fix", Model: "haiku", Tools: []string{"Read"}, Writes: true}},
	}

	t.Run("diffs against the current revision", func(t *testing.T) {
		t.Parallel()
		got := NewWorkflowPreview(factory.Previewed{Next: next, Current: current, HasCurrent: true})
		if got.Revision != 3 {
			t.Errorf("Revision = %d, want 3", got.Revision)
		}
		if want := (WorkflowRulesView{MaxFixRounds: 1, OnFailure: "fix"}); got.Rules != want {
			t.Errorf("Rules = %+v, want %+v", got.Rules, want)
		}
		want := "- maxFixRounds: 0\n" +
			"- onFailure: \n" +
			"+ maxFixRounds: 1\n" +
			"+ onFailure: fix\n" +
			"  step implement command= model= tools= writes=false\n" +
			"+ step fix command= model=haiku tools=Read writes=true"
		if diff := cmp.Diff(want, got.Diff); diff != "" {
			t.Errorf("Diff mismatch (-want +got):\n%s", diff)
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
