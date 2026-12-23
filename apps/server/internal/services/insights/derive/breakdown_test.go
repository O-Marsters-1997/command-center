package derive_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestDeriveTicket_Breakdown(t *testing.T) {
	t.Parallel()
	at := func(m int) time.Time { return day0.Add(time.Duration(m) * time.Minute) }
	min := func(m int) time.Duration { return time.Duration(m) * time.Minute }
	ready := derive.Stage{Key: "ready", Label: "Ready"}
	building := derive.Stage{Key: derive.BuildingStageKey, Label: "Building"}
	review := derive.Stage{Key: "in_review", Label: "In review"}
	stageOf := map[string]derive.Stage{
		"ready": ready, "running": building, "failed": building, "review_me": review,
	}
	states := []derive.StateFact{
		{State: "ready", EnteredAt: at(-5)},
		{State: "running", EnteredAt: at(10)},
		{State: "failed", EnteredAt: at(30)},
		{State: "running", EnteredAt: at(40)},
		{State: "review_me", EnteredAt: at(60)},
		{State: "merged", EnteredAt: at(101)},
	}
	runs := []derive.RunFact{
		{ID: 1, Step: "implement", StartedAt: at(9), EndedAt: at(30), WeightUSD: 2},
		{ID: 2, Step: "fix", StartedAt: at(40), EndedAt: at(50), WeightUSD: 1},
		{ID: 3, Step: "implement", StartedAt: at(45), EndedAt: at(55), WeightUSD: 0.5},
		{ID: 4, Kind: "follow_up", StartedAt: at(70), EndedAt: at(75), WeightUSD: 0.25},
	}

	tests := []struct {
		name  string
		facts derive.TicketFacts
		want  option.Option[derive.Breakdown]
	}{
		{
			name: "stages span launch to merge and steps are cut to building",
			facts: derive.TicketFacts{
				Runs: runs, States: states,
				LaunchedAt: option.Some(at(0)), MergedAt: option.Some(at(100)),
			},
			want: option.Some(derive.Breakdown{
				Tickets: 1,
				Stages: []derive.StageTime{
					{Stage: ready, Time: min(10)},
					{Stage: building, Time: min(50)},
					{Stage: review, Time: min(40)},
				},
				Steps: []derive.StepTime{
					{Step: "implement", Runs: 2, Time: min(25), SpendUSD: 2.5},
					{Step: "fix", Runs: 1, Time: min(10), SpendUSD: 1},
					{Step: "follow_up", Runs: 1, SpendUSD: 0.25},
				},
				BetweenSteps: min(15),
			}),
		},
		{
			name: "history starting after launch is stretched back to it",
			facts: derive.TicketFacts{
				States:     []derive.StateFact{{State: "mystery", EnteredAt: at(20)}},
				LaunchedAt: option.Some(at(0)), MergedAt: option.Some(at(30)),
			},
			want: option.Some(derive.Breakdown{
				Tickets: 1,
				Stages:  []derive.StageTime{{Stage: derive.Stage{Key: "mystery", Label: "mystery"}, Time: min(30)}},
			}),
		},
		{
			name:  "merged with no stage history",
			facts: derive.TicketFacts{Runs: runs, LaunchedAt: option.Some(at(0)), MergedAt: option.Some(at(100))},
			want:  option.Some(derive.Breakdown{Unrecorded: 1}),
		},
		{
			name:  "unmerged",
			facts: derive.TicketFacts{Runs: runs, States: states, LaunchedAt: option.Some(at(0))},
			want:  option.None[derive.Breakdown](),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := derive.DeriveTicket(tt.facts, spend.Factor{}, stageOf).Breakdown
			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(option.Option[derive.Breakdown]{})); diff != "" {
				t.Errorf("DeriveTicket().Breakdown mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSumBreakdowns(t *testing.T) {
	t.Parallel()
	at := func(m int) time.Time { return day0.Add(time.Duration(m) * time.Minute) }
	min := func(m int) time.Duration { return time.Duration(m) * time.Minute }
	ready := derive.Stage{Key: "ready", Label: "Ready"}
	building := derive.Stage{Key: derive.BuildingStageKey, Label: "Building"}
	stageOf := map[string]derive.Stage{"ready": ready, "running": building}
	ticket := func(step string, ran int) derive.TicketFacts {
		return derive.TicketFacts{
			States: []derive.StateFact{{State: "ready", EnteredAt: at(0)}, {State: "running", EnteredAt: at(5)}},
			Runs:   []derive.RunFact{{Step: step, StartedAt: at(5), EndedAt: at(5 + ran), WeightUSD: 1}},

			LaunchedAt: option.Some(at(0)), MergedAt: option.Some(at(35)),
		}
	}

	got := derive.SumBreakdowns([]derive.TicketFacts{
		ticket("check", 10), ticket("build", 20), ticket("build", 30),
		{MergedAt: option.Some(at(1))},
		{States: []derive.StateFact{{State: "running", EnteredAt: at(0)}}},
	}, stageOf)

	want := derive.Breakdown{
		Tickets: 3, Unrecorded: 1, BetweenSteps: min(30),
		Stages: []derive.StageTime{{Stage: building, Time: min(90)}, {Stage: ready, Time: min(15)}},
		Steps: []derive.StepTime{
			{Step: "build", Runs: 2, Time: min(50), SpendUSD: 2},
			{Step: "check", Runs: 1, Time: min(10), SpendUSD: 1},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SumBreakdowns() mismatch (-want +got):\n%s", diff)
	}
}
