package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestParseOutcome(t *testing.T) {
	t.Parallel()

	outcomes := []derive.Outcome{
		derive.OutcomePush, derive.OutcomeFailed, derive.OutcomeCutFailed, derive.OutcomeAsked, derive.OutcomeContinued,
		derive.OutcomePassed,
	}
	for _, want := range outcomes {
		t.Run(want.String(), func(t *testing.T) {
			t.Parallel()
			got, err := derive.ParseOutcome(want.String())
			if err != nil || got != want {
				t.Errorf("ParseOutcome(%q) = %v, %v, want %v", want.String(), got, err, want)
			}
		})
	}

	t.Run("an unknown string", func(t *testing.T) {
		t.Parallel()
		if _, err := derive.ParseOutcome("bogus"); err == nil {
			t.Error(`ParseOutcome("bogus") error = nil, want one`)
		}
	})
}

func TestOutcome_Glyph(t *testing.T) {
	t.Parallel()

	want := map[derive.Outcome]derive.GlyphWord{
		derive.OutcomePush:      derive.GlyphDone,
		derive.OutcomeContinued: derive.GlyphDone,
		derive.OutcomePassed:    derive.GlyphDone,
		derive.OutcomeAsked:     derive.GlyphAttention,
		derive.OutcomeFailed:    derive.GlyphFailed,
		derive.OutcomeCutFailed: derive.GlyphFailed,
	}
	for _, o := range derive.AllOutcomes() {
		if got := o.Glyph(); got != want[o] {
			t.Errorf("%v.Glyph() = %q, want %q", o, got, want[o])
		}
	}
}

func TestAsked(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		kind derive.RunKind
		file option.Option[string]
		want option.Option[string]
	}{
		{name: "no question file", kind: derive.RunKindAgent, file: option.None[string](), want: option.None[string]()},
		{
			name: "agent run asked", kind: derive.RunKindAgent,
			file: option.Some("Which database?"), want: option.Some("Which database?"),
		},
		{name: "follow-up run asked", kind: derive.RunKindFollowUp, file: option.Some("Which?"), want: option.Some("Which?")},
		{
			name: "unknown kind never asks", kind: derive.RunKindUnknown,
			file: option.Some("Which?"), want: option.None[string](),
		},
		{
			name: "surrounding space is trimmed", kind: derive.RunKindAgent,
			file: option.Some("\n  Which database?\n\n"), want: option.Some("Which database?"),
		},
		{
			name: "invalid utf-8 is dropped", kind: derive.RunKindAgent,
			file: option.Some("Which\xff database?"), want: option.Some("Which database?"),
		},
		{
			name: "an empty file still asks", kind: derive.RunKindAgent,
			file: option.Some(" \n"), want: option.Some("(the agent asked without writing a question)"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := derive.Asked(tt.kind, tt.file); got != tt.want {
				t.Errorf("Asked(%q, %v) = %v, want %v", tt.kind, tt.file, got, tt.want)
			}
		})
	}
}

func TestSettled(t *testing.T) {
	t.Parallel()

	w := workflow.Workflow{Steps: []workflow.Step{{Name: "implement"}, {Name: "check", Command: workflow.CommandVerify}}}
	run := func(step workflow.StepName, e workflow.StepEvidence) workflow.StepRun {
		return workflow.StepRun{ID: 1, Step: step, Evidence: e}
	}
	implemented := []workflow.StepRun{run("implement", workflow.StepEvidence{Commits: 1})}
	checked := func(code int) workflow.StepRun {
		return run("check", workflow.StepEvidence{ExitCode: option.Some(code), Commits: 1})
	}

	tests := []struct {
		name   string
		passes []workflow.StepRun
		run    workflow.StepRun
		want   derive.Outcome
	}{
		{name: "an implement step with commits passes", run: implemented[0], want: derive.OutcomePassed},
		{name: "an implement step without commits fails", run: run("implement", workflow.StepEvidence{}),
			want: derive.OutcomeFailed},
		{name: "the final step passing is Done", passes: implemented, run: checked(0), want: derive.OutcomePush},
		{name: "the final step failing parks", passes: implemented, run: checked(1), want: derive.OutcomeFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := derive.Settled(w, tt.passes, tt.run); got != tt.want {
				t.Errorf("Settled() = %v, want %v", got, tt.want)
			}
		})
	}
}
