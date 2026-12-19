package spend_test

import (
	"fmt"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestPct(t *testing.T) {
	t.Parallel()
	tests := []struct {
		utilization float64
		want        int
	}{{0, 0}, {0.004, 0}, {0.005, 1}, {0.42, 42}, {1, 100}}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.utilization), func(t *testing.T) {
			t.Parallel()
			if got := spend.Pct(tt.utilization); got != tt.want {
				t.Errorf("Pct(%v) = %d, want %d", tt.utilization, got, tt.want)
			}
		})
	}
}

func TestPaused(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		utilization float64
		limit       int
		want        bool
	}{
		{"no limit never pauses", 0.99, 0, false},
		{"below the limit", 0.79, 80, false},
		{"at the limit", 0.80, 80, true},
		{"above the limit", 0.95, 80, true},
		{"no reading yet", 0, 80, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := spend.Paused(tt.utilization, tt.limit); got != tt.want {
				t.Errorf("Paused(%v, %d) = %v, want %v", tt.utilization, tt.limit, got, tt.want)
			}
		})
	}
}

func TestShare(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		totalPct int
		factor   spend.Factor
		ccUSD    float64
		want     int
	}{
		{"calibrating shows no share", 40, spend.Factor{Value: 0.02, Basis: spend.Calibrating}, 5, 0},
		{"an estimate scales cc dollars", 40, spend.Factor{Value: 0.02, Basis: spend.Estimated}, 5, 10},
		{"a fit scales cc dollars", 40, spend.Factor{Value: 0.02, Basis: spend.Fitted}, 5, 10},
		{"share clamps to the window total", 40, spend.Factor{Value: 0.02, Basis: spend.Fitted}, 100, 40},
		{"negative factor clamps to zero", 40, spend.Factor{Value: -0.02, Basis: spend.Fitted}, 5, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := spend.Share(tt.totalPct, tt.factor, tt.ccUSD); got != tt.want {
				t.Errorf("Share(%d, %+v, %v) = %d, want %d", tt.totalPct, tt.factor, tt.ccUSD, got, tt.want)
			}
		})
	}
}

func TestKindPctWeek(t *testing.T) {
	t.Parallel()
	agent, followUp, total := spend.KindPctWeek(1, 3, 0.5)
	if agent != 50 || followUp != 150 || total != 200 {
		t.Errorf("KindPctWeek(1,3,0.5) = %v %v %v, want 50 150 200", agent, followUp, total)
	}
}
