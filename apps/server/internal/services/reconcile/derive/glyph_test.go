package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestState_Glyph(t *testing.T) {
	t.Parallel()

	want := map[derive.State]derive.GlyphWord{
		derive.Failed: derive.GlyphFailed, derive.PushFailed: derive.GlyphFailed,
		derive.CIFailed: derive.GlyphFailed, derive.ConflictsWithMain: derive.GlyphFailed,
		derive.RefreshConflicted:  derive.GlyphFailed,
		derive.VerificationFailed: derive.GlyphFailed, derive.Withdrawn: derive.GlyphFailed,
		derive.IssueClosed: derive.GlyphFailed,
		derive.ReviewMe:    derive.GlyphAttention, derive.NeedsYou: derive.GlyphAttention,
		derive.AwaitingInput: derive.GlyphAttention, derive.PushRefused: derive.GlyphAttention,
		derive.Parked:     derive.GlyphAttention,
		derive.AwaitingPR: derive.GlyphAttention,
		derive.Running:    derive.GlyphRunning,
		derive.Verifying:  derive.GlyphRunning, derive.WaitingToVerify: derive.GlyphPending,
		derive.PushPending: derive.GlyphPending, derive.Built: derive.GlyphPending,
		derive.Queued: derive.GlyphPending, derive.BaseMoved: derive.GlyphPending,
		derive.Checking: derive.GlyphChecking,
		derive.Ready:    derive.GlyphReady, derive.Cancelled: derive.GlyphReady,
		derive.Blocked: derive.GlyphBlocked, derive.WaitingOnProducerDeploy: derive.GlyphBlocked,
		derive.PRMerged: derive.GlyphDone,
	}
	if len(want) != len(derive.AllStates()) {
		t.Fatalf("table covers %d states, AllStates() has %d", len(want), len(derive.AllStates()))
	}
	for state, glyph := range want {
		t.Run(state.String(), func(t *testing.T) {
			t.Parallel()
			if got := state.Glyph(); got != glyph {
				t.Errorf("%s.Glyph() = %q, want %q", state, got, glyph)
			}
		})
	}
}

func TestOpenGlyph(t *testing.T) {
	t.Parallel()

	tests := map[derive.GlyphWord]bool{
		derive.GlyphFailed: true, derive.GlyphAttention: true, derive.GlyphRunning: true,
		derive.GlyphPending: true, derive.GlyphChecking: true, derive.GlyphReady: true, derive.GlyphBlocked: true,
		derive.GlyphDone: false, derive.GlyphUnknown: false,
	}
	for glyph, want := range tests {
		t.Run(string(glyph), func(t *testing.T) {
			t.Parallel()
			if got := derive.OpenGlyph(glyph); got != want {
				t.Errorf("OpenGlyph(%q) = %t, want %t", glyph, got, want)
			}
		})
	}
}

func TestRailGroup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		glyph  derive.GlyphWord
		group  string
		folded bool
	}{
		{glyph: derive.GlyphFailed, group: "needs-you"},
		{glyph: derive.GlyphAttention, group: "needs-you"},
		{glyph: derive.GlyphRunning, group: "in-flight"},
		{glyph: derive.GlyphPending, group: "in-flight"},
		{glyph: derive.GlyphChecking, group: "in-flight"},
		{glyph: derive.GlyphReady, group: "in-flight", folded: true},
		{glyph: derive.GlyphBlocked, group: "in-flight", folded: true},
		{glyph: derive.GlyphDone, group: "settled"},
	}
	for _, tt := range tests {
		t.Run(string(tt.glyph), func(t *testing.T) {
			t.Parallel()
			group, folded := derive.RailGroup(tt.glyph)
			if group != tt.group || folded != tt.folded {
				t.Errorf("RailGroup(%q) = %q, %t, want %q, %t", tt.glyph, group, folded, tt.group, tt.folded)
			}
		})
	}
}
