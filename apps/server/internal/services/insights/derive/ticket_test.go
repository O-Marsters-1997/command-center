package derive_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestDeriveTicket(t *testing.T) {
	t.Parallel()
	at := func(m int) time.Time { return day0.Add(time.Duration(m) * time.Minute) }
	runA := derive.RunFact{
		ID: 1, StartedAt: at(0), EndedAt: at(10), WeightUSD: 1, Tokens: 100, Tools: map[string]int{"Bash": 2, "Read": 1},
	}
	runB := derive.RunFact{
		ID: 2, StartedAt: at(20), EndedAt: at(50), WeightUSD: 2, Tokens: 50, Tools: map[string]int{"Bash": 1, "Edit": 3},
	}
	calibrating := spend.Factor{Value: 0.01, Basis: spend.Calibrating, Samples: spend.MinSamples - 1}

	tests := []struct {
		name  string
		facts derive.TicketFacts
		fit   spend.Factor
		want  derive.TicketReport
	}{
		{
			name: "unmerged with no pushes",
			facts: derive.TicketFacts{
				Runs: []derive.RunFact{runA},
			},
			fit: calibrate,
			want: derive.TicketReport{
				AgentsWorking: 10 * time.Minute, Tokens: 100, ToolCalls: 3, CostUSD: 1,
				PctWeek:    option.Some(spend.PctWeek(1, calibrate.Value)),
				Cumulative: []derive.SpendStep{{At: at(10), Tokens: 100}},
				Tools:      []derive.ToolCount{{Name: "Bash", Calls: 2}, {Name: "Read", Calls: 1}},
				Runs:       []derive.RunFact{runA},
			},
		},
		{
			name: "merged over two runs with red then green pushes",
			facts: derive.TicketFacts{
				Runs: []derive.RunFact{runB, runA},
				Pushes: []derive.PushFact{
					{At: at(5), Verdict: derive.PushRed},
					{At: at(30), Verdict: derive.PushGreen},
					{At: at(40), Verdict: derive.PushGreen},
				},
				LaunchedAt: option.Some(at(0)), MergedAt: option.Some(at(60)),
			},
			fit: calibrate,
			want: derive.TicketReport{
				Merged: true, LaunchToMerge: option.Some(60 * time.Minute),
				Breakdown:     option.Some(derive.Breakdown{Unrecorded: 1}),
				AgentsWorking: 40 * time.Minute, Tokens: 150, ToolCalls: 7, CostUSD: 3,
				PctWeek:       option.Some(spend.PctWeek(3, calibrate.Value)),
				PushesToGreen: option.Some(2),
				Cumulative:    []derive.SpendStep{{At: at(10), Tokens: 100}, {At: at(50), Tokens: 150}},
				Tools: []derive.ToolCount{
					{Name: "Bash", Calls: 3}, {Name: "Edit", Calls: 3}, {Name: "Read", Calls: 1},
				},
				Runs: []derive.RunFact{runB, runA},
			},
		},
		{
			name: "calibrating hides the share",
			facts: derive.TicketFacts{
				Runs:   []derive.RunFact{runA},
				Pushes: []derive.PushFact{{At: at(5), Verdict: derive.PushPending}},
			},
			fit: calibrating,
			want: derive.TicketReport{
				AgentsWorking: 10 * time.Minute, Tokens: 100, ToolCalls: 3, CostUSD: 1,
				Cumulative: []derive.SpendStep{{At: at(10), Tokens: 100}},
				Tools:      []derive.ToolCount{{Name: "Bash", Calls: 2}, {Name: "Read", Calls: 1}},
				Runs:       []derive.RunFact{runA},
			},
		},
		{
			name:  "no runs",
			facts: derive.TicketFacts{MergedAt: option.Some(at(60))},
			fit:   calibrate,
			want: derive.TicketReport{
				Merged: true, PctWeek: option.Some(0.0), Breakdown: option.Some(derive.Breakdown{Unrecorded: 1}),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.DeriveTicket(tt.facts, tt.fit, nil)
			opts := cmp.AllowUnexported(
				option.Option[time.Duration]{}, option.Option[float64]{},
				option.Option[int]{}, option.Option[derive.Breakdown]{},
			)
			if diff := cmp.Diff(tt.want, got, opts); diff != "" {
				t.Errorf("DeriveTicket mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
