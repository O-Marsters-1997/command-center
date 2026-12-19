package viewkit_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

func TestSpendOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		usd      float64
		week     spend.Factor
		want     viewkit.Spend
		wantLine string
	}{
		{
			name: "a fitted share leads, two places under one percent",
			usd:  2, week: spend.Factor{Value: 0.001, Basis: spend.Fitted},
			want:     viewkit.Spend{Pct: "0.20%", USD: "$2.00"},
			wantLine: "0.20% of the week ($2.00)",
		},
		{
			name: "one place from one percent up",
			usd:  25, week: spend.Factor{Value: 0.001, Basis: spend.Fitted},
			want:     viewkit.Spend{Pct: "2.5%", USD: "$25.00"},
			wantLine: "2.5% of the week ($25.00)",
		},
		{
			name: "an estimate is marked",
			usd:  5, week: spend.Factor{Value: 1.0 / 50, Basis: spend.Estimated},
			want:     viewkit.Spend{Pct: "~10.0%", USD: "$5.00", Estimated: true},
			wantLine: "~10.0% of the week ($5.00)",
		},
		{
			name: "calibrating keeps the dollars",
			usd:  1.5, week: spend.Factor{Basis: spend.Calibrating},
			want:     viewkit.Spend{Pct: "Calibrating", USD: "$1.50", Calibrating: true},
			wantLine: "$1.50 (calibrating)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := viewkit.SpendOf(tt.usd, tt.week)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("SpendOf(%v, %+v) mismatch (-want +got):\n%s", tt.usd, tt.week, diff)
			}
			if line := got.Line(); line != tt.wantLine {
				t.Errorf("SpendOf(%v, %+v).Line() = %q, want %q", tt.usd, tt.week, line, tt.wantLine)
			}
		})
	}
}
