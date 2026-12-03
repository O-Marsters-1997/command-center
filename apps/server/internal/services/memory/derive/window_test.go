package memory_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	memory "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
)

func TestWindow_Zoom(t *testing.T) {
	t.Parallel()
	at := now.Add(-3 * time.Hour)
	ending := func(span time.Duration) memory.Window { return memory.Window{From: now.Add(-span), To: now} }
	around := func(half time.Duration) memory.Window {
		return memory.Window{From: at.Add(-half), To: at.Add(half)}
	}
	tests := []struct {
		name   string
		w      memory.Window
		zoomIn bool
		want   memory.Window
		wantOK bool
	}{
		{"in centres on at", ending(24 * time.Hour), true, around(3 * time.Hour), true},
		{"out centres on at", ending(6 * time.Hour), false, around(12 * time.Hour), true},
		{"in stops below the minimum", ending(time.Hour), true, memory.Window{}, false},
		{"in lands on the minimum", ending(2 * time.Hour), true, around(15 * time.Minute), true},
		{"out lands on the maximum", ending(42 * time.Hour), false, around(84 * time.Hour), true},
		{"out refused past the maximum", ending(memory.MaxSpan), false, memory.Window{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			zoom := tt.w.ZoomOut
			if tt.zoomIn {
				zoom = tt.w.ZoomIn
			}
			got, ok := zoom(at).Get()
			if ok != tt.wantOK {
				t.Fatalf("zoom ok = %v, want %v", ok, tt.wantOK)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("zoom (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWindow_Pan(t *testing.T) {
	t.Parallel()
	w := memory.Window{From: now.Add(-3 * time.Hour), To: now.Add(-time.Hour)}
	tests := []struct {
		name    string
		buckets int
		want    memory.Window
	}{
		{"back one bucket", -1, memory.Window{From: w.From.Add(-5 * time.Minute), To: w.To.Add(-5 * time.Minute)}},
		{"forward two buckets", 2, memory.Window{From: w.From.Add(10 * time.Minute), To: w.To.Add(10 * time.Minute)}},
		{"forward past now stops at now", 1000, memory.Window{From: now.Add(-2 * time.Hour), To: now}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, w.Pan(tt.buckets, now)); diff != "" {
				t.Errorf("Pan(%d) (-want +got):\n%s", tt.buckets, diff)
			}
		})
	}
}
