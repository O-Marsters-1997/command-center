package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestWaveDepths(t *testing.T) {
	t.Parallel()

	type blocking = map[derive.TicketURL][]derive.TicketURL
	tests := []struct {
		name     string
		blocking blocking
		want     map[derive.TicketURL]int
	}{
		{
			name:     "a chain deepens by one per link",
			blocking: blocking{"a": nil, "b": {"a"}, "c": {"b"}},
			want:     map[derive.TicketURL]int{"a": 0, "b": 1, "c": 2},
		},
		{
			name:     "a diamond sits one past its deepest blocker",
			blocking: blocking{"a": nil, "b": {"a"}, "c": {"a"}, "d": {"b", "c"}},
			want:     map[derive.TicketURL]int{"a": 0, "b": 1, "c": 1, "d": 2},
		},
		{
			name:     "a blocker outside the feature is ignored",
			blocking: blocking{"a": {"elsewhere"}},
			want:     map[derive.TicketURL]int{"a": 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, derive.WaveDepths(tt.blocking)); diff != "" {
				t.Errorf("WaveDepths(%v) mismatch (-want +got):\n%s", tt.blocking, diff)
			}
		})
	}

	t.Run("a cycle terminates with finite depths", func(t *testing.T) {
		t.Parallel()
		got := derive.WaveDepths(blocking{"b": {"c"}, "c": {"b"}})
		if len(got) != 2 {
			t.Fatalf("WaveDepths(cycle) = %v, want both tickets", got)
		}
		for url, d := range got {
			if d < 0 || d > len(got) {
				t.Errorf("WaveDepths(cycle)[%s] = %d, want within 0..%d", url, d, len(got))
			}
		}
	})
}

func TestLaunchSelection(t *testing.T) {
	t.Parallel()

	picks := []derive.LaunchPick{
		{URL: "a"},
		{URL: "b", BlockedBy: []derive.TicketURL{"a", "gone"}},
		{URL: "c", BlockedBy: []derive.TicketURL{"a", "b", "c"}, Refused: true},
	}
	want := map[derive.TicketURL]derive.Selection{
		"a": {InitiallyTicked: true, Dependents: []derive.TicketURL{"b", "c"}},
		"b": {InitiallyTicked: true, Blockers: []derive.TicketURL{"a"}, Dependents: []derive.TicketURL{"c"}},
		"c": {InitiallyTicked: false, Blockers: []derive.TicketURL{"a", "b"}},
	}
	if diff := cmp.Diff(want, derive.LaunchSelection(picks)); diff != "" {
		t.Errorf("LaunchSelection mismatch (-want +got):\n%s", diff)
	}
}
