package derive_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestIntervals(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 9, 28, 8, 0, 0, 0, time.UTC)
	reading := func(w spend.Window, utilization float64, at time.Time) spend.Reading {
		return spend.Reading{Window: w, Utilization: utilization, At: at}
	}
	requests := []spend.Request{
		{At: at.Add(30 * time.Minute), Model: "claude-sonnet-5", Input: 1},
	}
	tests := []struct {
		name          string
		readings      []spend.Reading
		previous      map[spend.Window]spend.Reading
		wantIntervals []derive.Interval
	}{
		{
			name:     "pairs a reading with the previous one for its window",
			readings: []spend.Reading{reading(spend.FiveHour, 0.30, at.Add(time.Hour))},
			previous: map[spend.Window]spend.Reading{spend.FiveHour: reading(spend.FiveHour, 0.10, at)},
			wantIntervals: []derive.Interval{{
				Window: spend.FiveHour, Start: at, End: at.Add(time.Hour),
				UtilizationStart: 0.10, UtilizationEnd: 0.30, WeightUSD: spend.WeightOf(requests[0]),
			}},
		},
		{
			name:     "no previous reading closes nothing yet",
			readings: []spend.Reading{reading(spend.SevenDay, 0.10, at)},
		},
		{
			name:     "an older reading is ignored",
			readings: []spend.Reading{reading(spend.FiveHour, 0.15, at.Add(-time.Minute))},
			previous: map[spend.Window]spend.Reading{spend.FiveHour: reading(spend.FiveHour, 0.20, at)},
		},
		{
			name:     "a pair straddling a reset is skipped",
			readings: []spend.Reading{reading(spend.FiveHour, 0.10, at.Add(time.Hour))},
			previous: map[spend.Window]spend.Reading{spend.FiveHour: reading(spend.FiveHour, 0.95, at)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.Intervals(tt.readings, tt.previous, requests)
			if diff := cmp.Diff(tt.wantIntervals, got); diff != "" {
				t.Errorf("Intervals() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSpan(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 9, 28, 8, 0, 0, 0, time.UTC)

	t.Run("covers every interval", func(t *testing.T) {
		t.Parallel()
		intervals := []derive.Interval{
			{Window: spend.SevenDay, Start: at.Add(time.Hour), End: at.Add(3 * time.Hour)},
			{Window: spend.FiveHour, Start: at, End: at.Add(2 * time.Hour)},
		}
		from, to, ok := derive.Span(intervals)
		if !ok || !from.Equal(at) || !to.Equal(at.Add(3*time.Hour)) {
			t.Errorf("Span() = %s, %s, %v, want %s, %s, true", from, to, ok, at, at.Add(3*time.Hour))
		}
	})

	t.Run("no intervals has no span", func(t *testing.T) {
		t.Parallel()
		if _, _, ok := derive.Span(nil); ok {
			t.Error("Span(nil) ok = true, want false")
		}
	})
}
