package insights_test

import (
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestBuildTiles(t *testing.T) {
	t.Parallel()
	p := insights.ParseParams(url.Values{})
	change := option.Some(derive.Change{Fraction: -0.125, Tone: derive.ToneGood})
	cost := derive.Cost{
		Selected: derive.MetricTokens,
		Buckets:  []derive.Bucket{{N: 2}, {N: 0}, {N: 1}},
		Tiles: []derive.Tile{
			{Metric: derive.MetricTokens, Median: 12500, N: 12, Change: change, Spark: []float64{1, 3, 2}},
			{Metric: derive.MetricWall, Median: 4500, N: 12, Spark: []float64{1, 3, 2}},
			{Metric: derive.MetricTools, Median: 0, N: 0},
		},
	}

	tiles := insights.BuildTiles(p, cost, spend.Factor{})
	figures := make([]string, len(tiles))
	chips := make([]string, len(tiles))
	current := make([]bool, len(tiles))
	for i, tile := range tiles {
		figures[i], chips[i], current[i] = tile.Figure, tile.Chip, tile.Current
	}
	if diff := cmp.Diff([]bool{true, false, false}, current); diff != "" {
		t.Errorf("BuildTiles() current mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"12.5k", "1h 15m", "—"}, figures); diff != "" {
		t.Errorf("BuildTiles() figures mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"↘ -12.5%", "n too small", ""}, chips); diff != "" {
		t.Errorf("BuildTiles() chips mismatch (-want +got):\n%s", diff)
	}
	if tiles[0].Spark == "" {
		t.Errorf("BuildTiles() tokens spark is empty, want a path over two populated buckets")
	}

	cost.Buckets = []derive.Bucket{{N: 3}, {N: 0}, {N: 0}}
	if got := insights.BuildTiles(p, cost, spend.Factor{})[0].Spark; got != "" {
		t.Errorf("BuildTiles(one populated bucket) spark = %q, want it hidden", got)
	}

	cost.Calibrating = true
	cost.Tiles = []derive.Tile{{Metric: derive.MetricPct, Median: 0, N: 4}}
	got := insights.BuildTiles(p, cost, spend.Factor{Basis: spend.Calibrating, Samples: 3})[0].Figure
	if want := "Calibrating (3 intervals)"; got != want {
		t.Errorf("BuildTiles(calibrating) pct figure = %q, want %q", got, want)
	}
}

func TestBuildKPIs(t *testing.T) {
	t.Parallel()
	p := insights.ParseParams(url.Values{"range": {"7d"}})
	change := option.Some(derive.Change{Fraction: 0.1, Tone: derive.ToneBad})
	cost := derive.Cost{Tiles: []derive.Tile{{Metric: derive.MetricTokens, Median: 2500, N: 12, Change: change}}}
	rework := []insights.TileView{{
		Tile: derive.Tile{Metric: derive.Metric(derive.ReworkGreen)}, Figure: "80%", Chip: "↘ -5.0%",
	}}

	cur := derive.Totals{Tickets: 12, Tokens: 30000}
	prior := derive.Totals{Tickets: 9, Tokens: 20000}
	got := insights.BuildKPIs(p, cur, prior, cost, rework)
	want := []insights.KPIView{
		{Label: "Tokens spent", Value: "30.0k", Sub: "20.0k in the prior 7 days"},
		{Label: "Merged tickets", Value: "12", Sub: "9 in the prior 7 days"},
		{Label: "Tokens per merged ticket", Value: "2.5k", Sub: "↗ +10.0% vs the prior 7 days"},
		{Label: "First push green", Value: "80%", Sub: "↘ -5.0% vs the prior 7 days"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("BuildKPIs() mismatch (-want +got):\n%s", diff)
	}
}

func TestStageRanked(t *testing.T) {
	t.Parallel()
	flow := insights.StageRows([]derive.StageShare{
		{Stage: derive.SkillStage{Kind: derive.StageSetup}, Tokens: 1000, Share: 0.1},
		{Stage: derive.SkillStage{Kind: derive.StageSkill, Skill: "tdd"}, Tokens: 6000, Share: 0.6},
		{Stage: derive.SkillStage{Kind: derive.StageSkill, Skill: "review"}, Tokens: 2000, Share: 0.2},
		{Stage: derive.SkillStage{Kind: derive.StageResolve}, Tokens: 1000, Share: 0.1},
	})

	var got []string
	for _, r := range insights.StageRanked(flow) {
		got = append(got, r.Label+" "+r.Hue+" "+r.Pct)
	}
	want := []string{"tdd 1 60%", "review 2 20%", "Setup setup 10%", "Resolve resolve 10%"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("StageRanked() mismatch (-want +got):\n%s", diff)
	}
	if ranked := insights.StageRanked(flow); !ranked[0].Top || ranked[1].Top {
		t.Errorf("StageRanked() Top = %v %v, want only the first", ranked[0].Top, ranked[1].Top)
	}
}

func TestLedgerShares(t *testing.T) {
	t.Parallel()
	t.Run("parks scale to the most frequent reason and format tokens", func(t *testing.T) {
		t.Parallel()
		got := insights.ParkViews([]derive.ParkRow{
			{Reason: "ci", Times: 4, Tokens: 1500},
			{Reason: "scope", Times: 1, Tokens: 12},
		})
		want := []insights.ParkView{
			{Reason: "ci", Times: 4, Tokens: "1.5k", Share: 100},
			{Reason: "scope", Times: 1, Tokens: "12", Share: 25},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("ParkViews() mismatch (-want +got):\n%s", diff)
		}
	})
	t.Run("hotspots scale to the widest path and an empty ledger has no shares", func(t *testing.T) {
		t.Parallel()
		got := insights.HotspotViews([]derive.HotspotRow{{Path: "a.go", Tickets: 2}, {Path: "b.go", Tickets: 1, Repeats: 1}})
		want := []insights.HotspotView{
			{Path: "a.go", Tickets: 2, Share: 100},
			{Path: "b.go", Tickets: 1, Repeats: 1, Share: 50},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("HotspotViews() mismatch (-want +got):\n%s", diff)
		}
		if got := insights.HotspotViews(nil); len(got) != 0 {
			t.Errorf("HotspotViews(nil) = %v, want none", got)
		}
	})
}
