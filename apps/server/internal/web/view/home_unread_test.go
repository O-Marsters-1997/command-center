package view

import (
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

func TestUpdatedSince(t *testing.T) {
	t.Parallel()

	visit := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	stamp := func(d time.Duration) string { return visit.Add(d).Format(time.RFC3339) }
	tests := []struct {
		name  string
		stamp string
		visit option.Option[time.Time]
		want  bool
	}{
		{name: "activity after the visit", stamp: stamp(time.Minute), visit: option.Some(visit), want: true},
		{name: "activity before the visit", stamp: stamp(-time.Minute), visit: option.Some(visit)},
		{name: "no visit recorded", stamp: stamp(time.Minute), visit: option.None[time.Time]()},
		{name: "no activity stamp", visit: option.Some(visit)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			row := Row{Updated: Age{Stamp: tt.stamp}}
			if got := updatedSince(row, tt.visit); got != tt.want {
				t.Errorf("updatedSince(%q) = %v, want %v", tt.stamp, got, tt.want)
			}
		})
	}
}
