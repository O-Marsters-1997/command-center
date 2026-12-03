package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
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

func TestDisposition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		commits int
		want    derive.Outcome
	}{
		{name: "no commits after baseline derives failed", commits: 0, want: derive.OutcomeFailed},
		{name: "one commit after baseline derives push", commits: 1, want: derive.OutcomePush},
		{name: "several commits after baseline derives push", commits: 4, want: derive.OutcomePush},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := derive.Disposition(tt.commits); got != tt.want {
				t.Errorf("Disposition(%d) = %v, want %v", tt.commits, got, tt.want)
			}
		})
	}
}
