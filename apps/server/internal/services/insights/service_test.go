package insights_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

var now = time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

type cannedStore struct {
	mu        sync.Mutex
	merged    []derive.TicketFact
	conflicts derive.ConflictFacts
	rework    derive.ReworkFacts
	ticket    derive.TicketFacts
	spend     []derive.SpendDay
	breakdown []derive.TicketFacts
	err       error
	queries   []store.Query
}

func (s *cannedStore) MergedTicketFacts(_ context.Context, q store.Query) ([]derive.TicketFact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = append(s.queries, q)
	return s.merged, s.err
}

func (s *cannedStore) TicketFacts(context.Context, string) (derive.TicketFacts, error) {
	return s.ticket, s.err
}

func (s *cannedStore) ConflictFacts(context.Context, store.Query) (derive.ConflictFacts, error) {
	return s.conflicts, s.err
}

func (s *cannedStore) DailySpend(context.Context, store.Query) ([]derive.SpendDay, error) {
	return s.spend, s.err
}

func (s *cannedStore) ReworkFacts(context.Context, store.Query) (derive.ReworkFacts, error) {
	return s.rework, s.err
}

func (s *cannedStore) StepFacts(context.Context, store.Query) ([]derive.StepRunFact, []derive.StepParkFact, error) {
	return nil, nil, s.err
}

func (s *cannedStore) BreakdownFacts(context.Context, store.Query) ([]derive.TicketFacts, error) {
	return s.breakdown, s.err
}

func mergedFact() derive.TicketFact {
	return derive.TicketFact{
		Ticket: "https://github.com/acme/alpha/issues/7", Title: "Fix it", Repo: "alpha", Feature: "feat-a",
		FirstRunAt: now.Add(-50 * time.Hour), MergedAt: now.Add(-48 * time.Hour),
		Tokens: 1500, ToolCalls: 7,
	}
}

func cannedScope() insights.Scope {
	return insights.Scope{
		Repo: "alpha", Feature: "feat-a",
		Repos:    []viewkit.ScopeTab{{Label: "alpha"}, {Label: "beta"}},
		Features: []string{"feat-a", "feat-b"},
		Limits:   []viewkit.Gauge{{Label: "7 day", ResetsAt: now.Add(26 * time.Hour)}},
	}
}

func TestService_Page(t *testing.T) {
	t.Parallel()

	t.Run("the scope decides the repo and feature the facts are read for", func(t *testing.T) {
		t.Parallel()
		st := &cannedStore{merged: []derive.TicketFact{mergedFact()}}
		svc := insights.NewService(st, fixedClock{now})

		page, err := svc.Page(t.Context(), cannedScope(), insights.Params{Repo: "typo", Feature: "typo"})
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		if len(st.queries) == 0 || st.queries[0].Repo != "alpha" || st.queries[0].Feature != "feat-a" {
			t.Errorf("Page queried %+v, want the scope's repo and feature", st.queries)
		}
		if page.Params.Repo != "alpha" || page.Params.Feature != "feat-a" {
			t.Errorf("Page params = %+v, want the scope's repo and feature", page.Params)
		}
	})

	t.Run("the breakdown totals recorded tickets and counts the rest in the note", func(t *testing.T) {
		t.Parallel()
		recorded := derive.TicketFacts{
			States:     []derive.StateFact{{State: "running", EnteredAt: now.Add(-time.Hour)}},
			LaunchedAt: option.Some(now.Add(-time.Hour)), MergedAt: option.Some(now),
		}
		unrecorded := derive.TicketFacts{MergedAt: option.Some(now)}
		st := &cannedStore{breakdown: []derive.TicketFacts{recorded, recorded, unrecorded}}

		page, err := insights.NewService(st, fixedClock{now}).Page(t.Context(), cannedScope(), insights.ParseParams(nil))
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		want := insights.BreakdownView{
			Stages:       []insights.StageTimeView{{Label: "running", Time: "2h 00m", Width: "100.00"}},
			Steps:        []insights.StepTimeView{},
			BetweenSteps: "0s", Total: "2h 00m",
			Note: "1 merged ticket has no stage history and is left out.",
		}
		if diff := cmp.Diff(want, page.Breakdown); diff != "" {
			t.Errorf("Page breakdown mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("the page marks the current tabs and counts the merged tickets", func(t *testing.T) {
		t.Parallel()
		svc := insights.NewService(&cannedStore{merged: []derive.TicketFact{mergedFact()}}, fixedClock{now})

		page, err := svc.Page(t.Context(), cannedScope(), insights.ParseParams(nil))
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		var repos, features []bool
		for _, tab := range page.Repos {
			repos = append(repos, tab.Current)
		}
		for _, tab := range page.Features {
			features = append(features, tab.Current)
		}
		if diff := cmp.Diff([]bool{true, false}, repos); diff != "" {
			t.Errorf("Page repos current mismatch (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff([]bool{true, false}, features); diff != "" {
			t.Errorf("Page features current mismatch (-want +got):\n%s", diff)
		}
		if want := "1 merged ticket in the last 30 days in alpha"; page.Scope != want {
			t.Errorf("Page scope line = %q, want %q", page.Scope, want)
		}
		if want := "/api/insights/chart?feature=feat-a&repo=alpha"; page.ChartSrc != want {
			t.Errorf("Page chart src = %q, want %q", page.ChartSrc, want)
		}
		var rework []bool
		for _, tile := range page.ReworkView {
			rework = append(rework, tile.Current)
		}
		if diff := cmp.Diff([]bool{true, false, false}, rework); diff != "" {
			t.Errorf("Page rework tiles current mismatch (-want +got):\n%s", diff)
		}
		if got := page.Limits[0].ResetsIn; got != "in 1d 2h" {
			t.Errorf("Page limit resets in = %q, want %q", got, "in 1d 2h")
		}
	})

	t.Run("the page lists each merged ticket linking to its session", func(t *testing.T) {
		t.Parallel()
		svc := insights.NewService(&cannedStore{merged: []derive.TicketFact{mergedFact()}}, fixedClock{now})

		page, err := svc.Page(t.Context(), cannedScope(), insights.ParseParams(nil))
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		want := []insights.MergedView{{
			Ticket: "#7", Title: "Fix it", Href: "/s/acme/alpha/7", Feature: "feat-a",
			MergedAt: "2026-06-18T12:00:00Z", Tokens: "1.5k", Wall: "2h 00m",
			Spend: viewkit.Spend{Pct: "Calibrating", USD: "$0.00", Calibrating: true},
		}}
		if diff := cmp.Diff(want, page.Merged); diff != "" {
			t.Errorf("Page merged mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("the grouping tabs switch the per-ticket chart between tickets and weeks", func(t *testing.T) {
		t.Parallel()
		svc := insights.NewService(&cannedStore{merged: []derive.TicketFact{mergedFact()}}, fixedClock{now})

		page, err := svc.Page(t.Context(), cannedScope(), insights.ParseParams(map[string][]string{"view": {"week"}}))
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		want := []viewkit.ScopeTab{
			{Label: "Each ticket", Path: "/insights?feature=feat-a&repo=alpha"},
			{Label: "By week", Path: "/insights?feature=feat-a&repo=alpha&view=week", Current: true},
		}
		if diff := cmp.Diff(want, page.Views); diff != "" {
			t.Errorf("Page views mismatch (-want +got):\n%s", diff)
		}
		if want := "/api/insights/chart?feature=feat-a&repo=alpha&view=week"; page.ChartSrc != want {
			t.Errorf("Page chart src = %q, want %q", page.ChartSrc, want)
		}
	})

	t.Run("a page with no merged tickets is a console that removes each filter", func(t *testing.T) {
		t.Parallel()
		svc := insights.NewService(&cannedStore{}, fixedClock{now})

		page, err := svc.Page(t.Context(), cannedScope(), insights.ParseParams(nil))
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		var chips []string
		for _, c := range page.Empty.Unwrap().Chips {
			chips = append(chips, c.Label)
		}
		if diff := cmp.Diff([]string{"Repo: alpha", "Feature: feat-a", "Range: 30d"}, chips); diff != "" {
			t.Errorf("Page empty chips (-want +got):\n%s", diff)
		}
	})

	t.Run("an unfiltered page with no merged tickets is a first run", func(t *testing.T) {
		t.Parallel()
		svc := insights.NewService(&cannedStore{}, fixedClock{now})

		page, err := svc.Page(t.Context(), insights.Scope{}, insights.Params{Range: derive.RangeAll})
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		if got := page.Empty.Unwrap().Kind; got != viewkit.EmptyFirstRun {
			t.Errorf("Page empty kind = %q, want %q", got, viewkit.EmptyFirstRun)
		}
	})

	t.Run("a store failure fails the page", func(t *testing.T) {
		t.Parallel()
		boom := errors.New("boom")
		svc := insights.NewService(&cannedStore{err: boom}, fixedClock{now})

		if _, err := svc.Page(t.Context(), cannedScope(), insights.ParseParams(nil)); !errors.Is(err, boom) {
			t.Errorf("Page error = %v, want it to wrap %v", err, boom)
		}
	})
}

func TestService_CostChart(t *testing.T) {
	t.Parallel()
	svc := insights.NewService(&cannedStore{merged: []derive.TicketFact{mergedFact()}}, fixedClock{now})

	chart, err := svc.CostChart(t.Context(), cannedScope(), insights.ParseParams(nil))
	if err != nil {
		t.Fatalf("CostChart: %v", err)
	}
	if chart.Unit != "tokens" || len(chart.Dots) != 1 || len(chart.Buckets) == 0 {
		t.Fatalf("CostChart = %+v, want one tokens dot and buckets", chart)
	}
	if dot := chart.Dots[0]; dot.Ticket != "#7" || dot.Href != "/s/acme/alpha/7?log=insights" || dot.Value != 1500 {
		t.Errorf("CostChart dot = %+v, want #7 linking to its session with 1500 tokens", dot)
	}
}

func TestService_SpendChart(t *testing.T) {
	t.Parallel()
	day := func(d int) time.Time { return time.Date(2026, 6, d, 0, 0, 0, 0, time.UTC) }
	days := []derive.SpendDay{{Day: day(18), USD: 1.5}, {Day: day(20), USD: 2}}
	svc := insights.NewService(&cannedStore{spend: days}, fixedClock{now})
	params := insights.ParseParams(map[string][]string{"range": {"7d"}})
	tests := []struct {
		name      string
		week      spend.Factor
		wantUnit  string
		wantValue []float64
	}{
		{"calibrating plots dollars", spend.Factor{Basis: spend.Calibrating}, "usd", []float64{0, 0, 0, 0, 1.5, 0, 2}},
		{
			"a known factor plots the weekly share", spend.Factor{Value: 0.01, Basis: spend.Estimated},
			"pct", []float64{0, 0, 0, 0, 1.5, 0, 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sc := cannedScope()
			sc.Week = tt.week
			got, err := svc.SpendChart(t.Context(), sc, params)
			if err != nil {
				t.Fatalf("SpendChart: %v", err)
			}
			if got.Unit != tt.wantUnit {
				t.Errorf("SpendChart unit = %q, want %q", got.Unit, tt.wantUnit)
			}
			var values, usd []float64
			for _, d := range got.Days {
				values, usd = append(values, d.Value), append(usd, d.USD)
			}
			if diff := cmp.Diff(tt.wantValue, values); diff != "" {
				t.Errorf("SpendChart values mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff([]float64{0, 0, 0, 0, 1.5, 0, 2}, usd); diff != "" {
				t.Errorf("SpendChart dollars mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestService_ReworkChart(t *testing.T) {
	t.Parallel()
	svc := insights.NewService(&cannedStore{merged: []derive.TicketFact{mergedFact()}}, fixedClock{now})

	params := insights.ParseParams(map[string][]string{"rework": {"pushes"}})
	chart, err := svc.ReworkChart(t.Context(), cannedScope(), params)
	if err != nil {
		t.Fatalf("ReworkChart: %v", err)
	}
	if chart.Metric != derive.ReworkPushes || len(chart.Weeks) == 0 || len(chart.Histogram) == 0 {
		t.Errorf("ReworkChart = %+v, want the pushes metric with weeks and a histogram", chart)
	}
}
