package derive_test

import (
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestStackDepth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		branch       string
		baseByBranch map[string]string
		want         int
	}{
		{
			name:         "a branch with no recorded base is a root",
			branch:       "cc-1",
			baseByBranch: map[string]string{},
			want:         0,
		},
		{
			name:         "a branch based on main is a root",
			branch:       "cc-1",
			baseByBranch: map[string]string{"cc-1": "main"},
			want:         0,
		},
		{
			name:         "one hop off a root is depth one",
			branch:       "cc-2",
			baseByBranch: map[string]string{"cc-1": "main", "cc-2": "cc-1"},
			want:         1,
		},
		{
			name:   "a chain three deep counts every hop",
			branch: "cc-4",
			baseByBranch: map[string]string{
				"cc-1": "main", "cc-2": "cc-1", "cc-3": "cc-2", "cc-4": "cc-3",
			},
			want: 3,
		},
		{
			name:   "a fan-out sibling is depth one regardless of the other siblings",
			branch: "cc-5",
			baseByBranch: map[string]string{
				"cc-1": "main", "cc-2": "cc-1", "cc-3": "cc-1", "cc-4": "cc-1", "cc-5": "cc-1",
			},
			want: 1,
		},
		{
			name:         "a cycle terminates rather than looping forever",
			branch:       "cc-a",
			baseByBranch: map[string]string{"cc-a": "cc-b", "cc-b": "cc-a"},
			want:         1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := derive.StackDepth(tt.branch, tt.baseByBranch); got != tt.want {
				t.Errorf("StackDepth(%q) = %d, want %d", tt.branch, got, tt.want)
			}
		})
	}
}

func TestWaveNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		blocking map[derive.TicketURL][]derive.TicketURL
		want     map[derive.TicketURL]int
	}{
		{name: "no tickets", blocking: map[derive.TicketURL][]derive.TicketURL{}, want: map[derive.TicketURL]int{}},
		{
			name:     "independent tickets share wave one",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": nil, "b": nil},
			want:     map[derive.TicketURL]int{"a": 1, "b": 1},
		},
		{
			name:     "a chain climbs one wave per link",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": nil, "b": {"a"}, "c": {"b"}},
			want:     map[derive.TicketURL]int{"a": 1, "b": 2, "c": 3},
		},
		{
			name:     "a ticket sits one wave past its deepest blocker",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": nil, "b": {"a"}, "c": {"a", "b"}},
			want:     map[derive.TicketURL]int{"a": 1, "b": 2, "c": 3},
		},
		{
			name:     "a blocker outside the set is ignored",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": {"elsewhere"}},
			want:     map[derive.TicketURL]int{"a": 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.WaveNumbers(tt.blocking)
			if !maps.Equal(got, tt.want) {
				t.Errorf("WaveNumbers(%v) = %v, want %v", tt.blocking, got, tt.want)
			}
			highest := 0
			for _, wave := range got {
				highest = max(highest, wave)
			}
			if count := derive.WaveCount(tt.blocking); count != highest {
				t.Errorf("WaveCount(%v) = %d, want the highest wave %d", tt.blocking, count, highest)
			}
		})
	}
}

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

func TestWaveCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		blocking map[derive.TicketURL][]derive.TicketURL
		want     int
	}{
		{name: "no tickets", blocking: map[derive.TicketURL][]derive.TicketURL{}, want: 0},
		{
			name:     "independent tickets share one wave",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": nil, "b": nil},
			want:     1,
		},
		{
			name:     "a chain is one wave per link",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": nil, "b": {"a"}, "c": {"b"}},
			want:     3,
		},
		{
			name:     "a blocker outside the set is ignored",
			blocking: map[derive.TicketURL][]derive.TicketURL{"a": {"elsewhere"}},
			want:     1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := derive.WaveCount(tt.blocking); got != tt.want {
				t.Errorf("WaveCount(%v) = %d, want %d", tt.blocking, got, tt.want)
			}
		})
	}
}
