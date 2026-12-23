package workflow_test

import (
	"slices"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
)

func TestWorkflow_AgentSteps(t *testing.T) {
	t.Parallel()
	w := workflow.Workflow{
		Steps: []workflow.Step{{Name: "setup", Command: workflow.CommandSetup}, {Name: "implement"}},
		Events: []workflow.Step{
			{Name: workflow.EventRedCI, Routes: []workflow.Route{{Verdict: "fixed", Kind: workflow.RouteDone}}},
			{Name: workflow.EventMessages, Routes: []workflow.Route{{Kind: workflow.RouteStep, Step: "implement"}}},
		},
	}

	var got []workflow.StepName
	for _, s := range w.AgentSteps() {
		got = append(got, s.Name)
	}
	if want := []workflow.StepName{"implement", workflow.EventRedCI}; !slices.Equal(got, want) {
		t.Errorf("AgentSteps() = %v, want %v", got, want)
	}
}

func TestStep_Resolve(t *testing.T) {
	t.Parallel()
	choice := func(model string, effort workflow.Effort) workflow.AgentChoice {
		return workflow.AgentChoice{Model: model, Effort: option.Some(effort)}
	}
	chosen := []workflow.StepChoice{{Step: "implement", Choice: choice("opus", workflow.EffortHigh)}}
	legacy := choice("haiku", workflow.EffortLow)

	tests := []struct {
		name   string
		step   workflow.Step
		picked workflow.AgentChoice
		want   workflow.AgentChoice
	}{
		{
			name: "the step choice beats the launch-wide one",
			step: workflow.Step{Name: "implement"},
			want: choice("opus", workflow.EffortHigh),
		},
		{
			name: "a step's model keeps the chosen effort",
			step: workflow.Step{Name: "implement", Model: "sonnet"},
			want: choice("sonnet", workflow.EffortHigh),
		},
		{
			name:   "a step's effort beats a follow-up pick",
			step:   workflow.Step{Name: "implement", Effort: option.Some(workflow.EffortMax)},
			picked: choice("fable", workflow.EffortMedium),
			want:   choice("fable", workflow.EffortMax),
		},
		{
			name: "a step with no choice takes the launch-wide one",
			step: workflow.Step{Name: "review"},
			want: legacy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.step.Resolve(tt.picked, chosen, legacy); got != tt.want {
				t.Errorf("Resolve() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
