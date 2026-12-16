package derive_test

import (
	"slices"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
)

func TestDeriveStepStats(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		runs  []derive.StepRunFact
		parks []derive.StepParkFact
		want  []derive.StepStats
	}{
		{name: "empty", want: []derive.StepStats{}},
		{
			name: "revisions of one step are separate rows",
			runs: []derive.StepRunFact{
				{Workflow: "w", Revision: 1, Step: "build", Verdict: "passed", Seconds: 10, Spend: 1},
				{Workflow: "w", Revision: 1, Step: "build", Round: 2, Verdict: "failed", Seconds: 30, Spend: 2},
				{Workflow: "w", Revision: 2, Step: "build", Verdict: "passed", Seconds: 5, Spend: 0.5},
			},
			want: []derive.StepStats{
				{Workflow: "w", Revision: 1, Step: "build", Runs: 2, PassRate: 0.5, MeanRounds: 1, MeanSeconds: 20, Spend: 3},
				{Workflow: "w", Revision: 2, Step: "build", Runs: 1, PassRate: 1, MeanSeconds: 5, Spend: 0.5},
			},
		},
		{
			name: "runs without a verdict stay out of the pass rate",
			runs: []derive.StepRunFact{
				{Workflow: "w", Revision: 1, Step: "s", Verdict: "passed"},
				{Workflow: "w", Revision: 1, Step: "s"},
			},
			want: []derive.StepStats{{Workflow: "w", Revision: 1, Step: "s", Runs: 2, PassRate: 1}},
		},
		{
			name: "parks count against the step's runs",
			runs: []derive.StepRunFact{
				{Workflow: "w", Revision: 1, Step: "s", Verdict: "failed"},
				{Workflow: "w", Revision: 1, Step: "s", Verdict: "failed"},
				{Workflow: "a", Revision: 3, Step: "t", Verdict: "skipped"},
			},
			parks: []derive.StepParkFact{
				{Workflow: "w", Revision: 1, Step: "s"},
				{Workflow: "w", Revision: 1},
				{Workflow: "w", Revision: 9, Step: "gone"},
			},
			want: []derive.StepStats{
				{Workflow: "a", Revision: 3, Step: "t", Runs: 1},
				{Workflow: "w", Revision: 1, Step: "s", Runs: 2, ParkRate: 0.5},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.DeriveStepStats(tt.runs, tt.parks)
			if !slices.Equal(got, tt.want) {
				t.Errorf("DeriveStepStats() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
