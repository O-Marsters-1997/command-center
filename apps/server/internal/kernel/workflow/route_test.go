package workflow_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
)

func routedWorkflow() workflow.Workflow {
	to := func(verdict workflow.Verdict, step workflow.StepName, commits bool) workflow.Route {
		return workflow.Route{Verdict: verdict, Kind: workflow.RouteStep, Step: step, Commits: commits}
	}
	done := workflow.Route{Verdict: "answered", Kind: workflow.RouteDone}
	return workflow.Workflow{
		Format:       workflow.FormatRoutes,
		MaxFixRounds: 2,
		Steps: []workflow.Step{
			{Name: "implement", Routes: []workflow.Route{to("done", "check", true), done}},
			{
				Name: "check", Command: workflow.CommandVerify, Judges: workflow.JudgesCommit,
				Routes: []workflow.Route{to("passed", "review", false), to("failed", "fix", false)},
			},
			{Name: "review", Judges: workflow.JudgesChange, Routes: []workflow.Route{
				to("clean", "pr", false), to("findings", "fix", false), to("rethink", "implement", false),
			}},
			{Name: "fix", Routes: []workflow.Route{to("fixed", "check", true)}},
			{Name: "pr", Routes: []workflow.Route{{Verdict: "written", Kind: workflow.RouteDone}}},
		},
	}
}

func said(verdict workflow.Verdict, commits int) workflow.StepEvidence {
	return workflow.StepEvidence{Reported: option.Some(verdict), Commits: commits}
}

func walk(w workflow.Workflow, evidence []workflow.StepEvidence) (steps string, next workflow.Next) {
	var (
		history []workflow.StepRun
		names   []string
	)
	next = w.Next(nil, workflow.Input{})
	for _, e := range evidence {
		if next.Kind != workflow.NextRun {
			break
		}
		name := next.Step.Unwrap().Name
		names = append(names, string(name))
		id := kernel.RunID(len(history) + 1)
		history = append(history, workflow.StepRun{ID: id, Step: name, Evidence: e, Cause: next.Cause})
		next = w.Next(history, workflow.Input{})
	}
	return strings.Join(names, " "), next
}

func TestWorkflow_Next_routes(t *testing.T) {
	t.Parallel()

	passed := workflow.StepEvidence{ExitCode: option.Some(0)}
	failed := workflow.StepEvidence{ExitCode: option.Some(1)}
	skipped := workflow.StepEvidence{ExitCode: option.Some(0), Skipped: true}
	built := said("done", 1)
	fixed := said("fixed", 1)

	tests := []struct {
		name     string
		evidence []workflow.StepEvidence
		steps    string
		kind     workflow.NextKind
		reason   string
	}{
		{
			name:     "follows each verdict through a fix to done",
			evidence: []workflow.StepEvidence{built, failed, fixed, passed, said("clean", 0), said("written", 0)},
			steps:    "implement check fix check review pr",
			kind:     workflow.NextDone,
		},
		{
			name:     "a skipped command follows passed",
			evidence: []workflow.StepEvidence{built, skipped},
			steps:    "implement check",
			kind:     workflow.NextRun,
		},
		{
			name:     "a done route ends the ticket",
			evidence: []workflow.StepEvidence{said("answered", 0)},
			steps:    "implement",
			kind:     workflow.NextDone,
		},
		{
			name:     "missing verdict parks",
			evidence: []workflow.StepEvidence{{Commits: 1}},
			steps:    "implement",
			kind:     workflow.NextPark,
			reason:   "no listed verdict",
		},
		{
			name:     "unlisted verdict parks",
			evidence: []workflow.StepEvidence{said("shipped", 1)},
			steps:    "implement",
			kind:     workflow.NextPark,
			reason:   "no listed verdict",
		},
		{
			name:     "commits verdict with no commit parks",
			evidence: []workflow.StepEvidence{said("done", 0)},
			steps:    "implement",
			kind:     workflow.NextPark,
			reason:   "made no commit",
		},
		{
			name:     "fix rounds run out",
			evidence: []workflow.StepEvidence{built, failed, fixed, passed, said("findings", 0), fixed, failed},
			steps:    "implement check fix check review fix check",
			kind:     workflow.NextPark,
			reason:   "after 2 fix rounds",
		},
		{
			name:     "rounds still count after a route back to the first step",
			evidence: []workflow.StepEvidence{built, failed, fixed, passed, said("rethink", 0), built, failed},
			steps:    "implement check fix check review implement check",
			kind:     workflow.NextPark,
			reason:   "after 2 fix rounds",
		},
		{
			name:     "an asked step parks",
			evidence: []workflow.StepEvidence{{Asked: true}},
			steps:    "implement",
			kind:     workflow.NextPark,
			reason:   "ended asked",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			steps, next := walk(routedWorkflow(), tt.evidence)
			if diff := cmp.Diff(tt.steps, steps); diff != "" {
				t.Errorf("steps run (-want +got):\n%s", diff)
			}
			if next.Kind != tt.kind || !strings.Contains(string(next.Reason), tt.reason) {
				t.Errorf("Next() = kind %v reason %q, want kind %v reason containing %q",
					next.Kind, next.Reason, tt.kind, tt.reason)
			}
		})
	}

	t.Run("the pending copy of the run being settled is no fix round", func(t *testing.T) {
		t.Parallel()
		w := routedWorkflow()
		w.MaxFixRounds = 1
		history := []workflow.StepRun{
			{ID: 1, Step: "implement", Evidence: built, Cause: workflow.Cause{Kind: workflow.CauseStart}},
			{ID: 2, Step: "check"},
			{ID: 2, Step: "check", Evidence: failed},
		}
		if next := w.Next(history, workflow.Input{}); next.Kind != workflow.NextRun {
			t.Errorf("Next() = kind %v reason %q, want the fix to run", next.Kind, next.Reason)
		}
	})

	t.Run("a fix round names the judging step and its verdict", func(t *testing.T) {
		t.Parallel()
		_, next := walk(routedWorkflow(), []workflow.StepEvidence{built, failed})
		want := workflow.Cause{Kind: workflow.CauseRound, Step: "check", Verdict: workflow.VerdictFailed}
		if diff := cmp.Diff(want, next.Cause); diff != "" {
			t.Errorf("Next().Cause (-want +got):\n%s", diff)
		}
		if next.Round != 1 {
			t.Errorf("Next().Round = %d, want 1", next.Round)
		}
	})
}
