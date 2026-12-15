package workflow_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func TestWorkflow_Next(t *testing.T) {
	t.Parallel()

	w := workflow.Workflow{
		MaxFixRounds: 2,
		OnFailure:    option.Some(workflow.StepName("fix")),
		Steps: []workflow.Step{
			{Name: "setup", Command: workflow.CommandSetup},
			{Name: "implement"},
			{Name: "check", Command: workflow.CommandVerify},
			{Name: "fix"},
			{Name: "pr"},
		},
	}
	run := func(step workflow.StepName, o workflow.Outcome) workflow.StepRun {
		return workflow.StepRun{Step: step, Outcome: option.Some(o)}
	}
	passed, failed := derive.OutcomePassed, derive.OutcomeFailed
	live := workflow.StepRun{Step: "implement", Alive: true}

	tests := []struct {
		name      string
		pass      []workflow.StepRun
		hasVerify bool
		kind      workflow.NextKind
		step      workflow.StepName
		round     int
		reason    string
	}{
		{name: "empty pass runs the first step", hasVerify: true, kind: workflow.NextRun, step: "setup"},
		{
			name: "passed step runs the next", hasVerify: true,
			pass: []workflow.StepRun{run("setup", passed)},
			kind: workflow.NextRun, step: "implement",
		},
		{
			name: "failed check runs fix", hasVerify: true,
			pass: []workflow.StepRun{run("setup", passed), run("implement", passed), run("check", failed)},
			kind: workflow.NextRun, step: "fix", round: 1,
		},
		{
			name: "fix re-runs check", hasVerify: true,
			pass: []workflow.StepRun{
				run("setup", passed), run("implement", passed), run("check", failed), run("fix", passed),
			},
			kind: workflow.NextRun, step: "check", round: 1,
		},
		{
			name: "second failure runs a second fix", hasVerify: true,
			pass: []workflow.StepRun{
				run("setup", passed), run("implement", passed),
				run("check", failed), run("fix", passed), run("check", failed),
			},
			kind: workflow.NextRun, step: "fix", round: 2,
		},
		{
			name: "third failure parks naming the step", hasVerify: true,
			pass: []workflow.StepRun{
				run("setup", passed), run("implement", passed),
				run("check", failed), run("fix", passed), run("check", failed), run("fix", passed), run("check", failed),
			},
			kind: workflow.NextPark, reason: "step check",
		},
		{
			name: "fix that fails parks naming fix", hasVerify: true,
			pass: []workflow.StepRun{
				run("setup", passed), run("implement", passed), run("check", failed), run("fix", failed),
			},
			kind: workflow.NextPark, reason: "step fix",
		},
		{
			name: "failed implement exhausting fix rounds says so", hasVerify: true,
			pass: []workflow.StepRun{
				run("setup", passed), run("implement", failed), run("fix", passed),
				run("implement", failed), run("fix", passed), run("implement", failed),
			},
			kind: workflow.NextPark, reason: "still failing after 2 fix rounds",
		},
		{
			name: "a live run means no next step", hasVerify: true,
			pass: []workflow.StepRun{run("setup", passed), live},
			kind: workflow.NextNone,
		},
		{name: "empty pass skips command steps without a verify command", kind: workflow.NextRun, step: "implement"},
		{
			name: "no verify command skips check",
			pass: []workflow.StepRun{run("implement", passed)},
			kind: workflow.NextRun, step: "pr",
		},
		{
			name: "final step pushing is done", hasVerify: true,
			pass: []workflow.StepRun{run("setup", passed), run("pr", derive.OutcomePush)},
			kind: workflow.NextDone,
		},
		{
			name: "final step failing parks", hasVerify: true,
			pass: []workflow.StepRun{run("setup", passed), run("pr", failed)},
			kind: workflow.NextPark, reason: "step pr",
		},
		{
			name: "a pass starts at the latest first step", hasVerify: true,
			pass: []workflow.StepRun{
				run("setup", passed), run("implement", passed), run("check", passed), run("pr", failed), run("setup", passed),
			},
			kind: workflow.NextRun, step: "implement",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := w.Next(tt.pass, tt.hasVerify)
			if got.Kind != tt.kind {
				t.Fatalf("Next kind = %v, want %v (reason %q)", got.Kind, tt.kind, got.Reason)
			}
			switch {
			case tt.step == "" && got.Step.IsSome():
				t.Errorf("Next step = %q, want none", got.Step.Unwrap().Name)
			case tt.step != "" && (got.Step.IsNone() || got.Step.Unwrap().Name != tt.step):
				t.Errorf("Next step = %v, want %q", got.Step, tt.step)
			}
			if got.Round != tt.round {
				t.Errorf("Next round = %d, want %d", got.Round, tt.round)
			}
			if !strings.Contains(string(got.Reason), tt.reason) {
				t.Errorf("Next reason = %q, want it to contain %q", got.Reason, tt.reason)
			}
		})
	}
}

func TestResumable(t *testing.T) {
	t.Parallel()

	w := workflow.Workflow{Steps: []workflow.Step{
		{Name: "read", Tools: []string{"Read"}},
		{Name: "implement", Tools: []string{"Read", "Edit"}},
		{Name: "check", Command: workflow.CommandVerify},
		{Name: "fix", Tools: []string{"Bash", "Write"}},
		{Name: "pr", Tools: []string{"Read"}},
		{Name: "open"},
	}}
	read := workflow.StepRun{ID: 5, Step: "read"}
	pr := workflow.StepRun{ID: 6, Step: "pr"}
	implement := workflow.StepRun{ID: 1, Step: "implement"}
	check := workflow.StepRun{ID: 2, Step: "check", Command: true}
	fix := workflow.StepRun{ID: 3, Step: "fix"}

	tests := []struct {
		name string
		pass []workflow.StepRun
		want derive.RunID
	}{
		{name: "empty pass"},
		{name: "only a command run", pass: []workflow.StepRun{check}},
		{name: "skips read-only steps after implement", pass: []workflow.StepRun{implement, read, pr}, want: 1},
		{name: "a step outside the workflow is skipped", pass: []workflow.StepRun{implement, {ID: 7, Step: "gone"}}, want: 1},
		{name: "a step with no tool list can edit", pass: []workflow.StepRun{implement, {ID: 8, Step: "open"}}, want: 8},
		{name: "skips the command run after implement", pass: []workflow.StepRun{implement, check}, want: 1},
		{name: "prefers the later fix", pass: []workflow.StepRun{implement, check, fix, check}, want: 3},
		{name: "ignores liveness and outcome", pass: []workflow.StepRun{
			implement, {ID: 4, Step: "fix", Alive: true, Outcome: option.Some(derive.OutcomeFailed)},
		}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got derive.RunID
			if r := w.Resumable(tt.pass); r.IsSome() {
				got = r.Unwrap().ID
			}
			if got != tt.want {
				t.Errorf("Resumable() run = %d, want %d (0 is none)", got, tt.want)
			}
		})
	}
}

func TestStep_StepOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		step workflow.Step
		ev   workflow.StepEvidence
		want workflow.Outcome
	}{
		{"command exit zero", workflow.Step{Command: workflow.CommandVerify}, workflow.StepEvidence{ExitCode: option.Some(0)},
			derive.OutcomePassed},
		{"command exit one", workflow.Step{Command: workflow.CommandVerify}, workflow.StepEvidence{ExitCode: option.Some(1)},
			derive.OutcomeFailed},
		{"command never exited", workflow.Step{Command: workflow.CommandVerify}, workflow.StepEvidence{}, derive.OutcomeFailed},
		{
			"writer with handoff", workflow.Step{Writes: true},
			workflow.StepEvidence{Handoff: option.Some("notes")}, derive.OutcomePassed,
		},
		{
			"writer with findings", workflow.Step{Writes: true},
			workflow.StepEvidence{Handoff: option.Some("FINDINGS\n- a.go:1 wrong")}, derive.OutcomeFailed,
		},
		{
			"writer with blank handoff", workflow.Step{Writes: true},
			workflow.StepEvidence{Handoff: option.Some(" \n")}, derive.OutcomeFailed,
		},
		{"editor with commits", workflow.Step{}, workflow.StepEvidence{Commits: 1}, derive.OutcomePassed},
		{"editor without commits", workflow.Step{}, workflow.StepEvidence{}, derive.OutcomeFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.step.StepOutcome(tt.ev); got != tt.want {
				t.Errorf("StepOutcome() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestComposeStep(t *testing.T) {
	t.Parallel()

	ticket := workflow.Ticket{URL: "https://example.test/issues/7"}
	pass := []workflow.StepRun{
		{Step: "read", Handoff: option.Some("first notes")},
		{Step: "implement"},
		{Step: "review", Handoff: option.Some("second notes")},
	}
	got := workflow.ComposeStep(ticket, workflow.Step{Prompt: "Do the thing."}, pass)

	rest := got
	for _, want := range []string{"Do the thing.", string(ticket.URL), "first notes", "second notes"} {
		i := strings.Index(rest, want)
		if i < 0 {
			t.Fatalf("ComposeStep() = %q, want %q in order", got, want)
		}
		rest = rest[i+len(want):]
	}
}
