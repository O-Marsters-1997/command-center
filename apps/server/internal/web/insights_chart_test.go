package web_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestInsightsChart(t *testing.T) {
	t.Parallel()
	now := testNow.Add(31*24*time.Hour + 3*time.Hour)
	const url = "https://github.com/acme/alpha/issues/7"

	store := openStore(t)
	reconciletest.FeatureTicket(t, store, url, "alpha", "feat-a")
	id := reconciletest.Run(t, store, reconciletest.RunOpts{
		TicketURL: url, Kind: "agent", BaselineSHA: "deadbeef", PromptHash: "h", StartedAt: now.Add(-3 * time.Hour),
	})
	err := store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(id), Outcome: derive.OutcomePush, Cost: option.Some(4.20),
		Metrics: option.Some(agentlog.RunMetrics{Input: 1000, Output: 500, Tools: map[string]int{"Bash": 7}}),
		EndedAt: now.Add(-2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("RecordDisposition: %v", err)
	}
	reconciletest.Merged(t, store, url, now.Add(-time.Hour))
	server := newServer(store, now)

	for _, path := range []string{
		"/api/insights/chart", "/api/insights/chart?metric=pct", "/api/insights/chart?metric=tools",
		"/api/insights/chart?metric=wall&view=week&range=7d",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			var got insights.ChartWire
			if err := json.Unmarshal([]byte(renderPath(t, server, path)), &got); err != nil {
				t.Fatalf("GET %s: decode: %v", path, err)
			}
			if len(got.Dots) != 1 || got.Dots[0].Href != "/s/acme/alpha/7?log=insights" || got.Dots[0].Ticket != "#7" {
				t.Errorf("GET %s dots = %+v, want one dot linking to the session page", path, got.Dots)
			}
			if len(got.Buckets) == 0 || got.Unit == "" {
				t.Errorf("GET %s = %+v, want buckets and a unit", path, got)
			}
		})
	}

	t.Run("rework mode answers weeks and a histogram for the chosen metric", func(t *testing.T) {
		t.Parallel()
		var got insights.ReworkWire
		if err := json.Unmarshal([]byte(renderPath(t, server, "/api/insights/rework?rework=pushes")), &got); err != nil {
			t.Fatalf("GET /insights/rework: decode: %v", err)
		}
		if got.Metric != "pushes" || len(got.Weeks) == 0 || len(got.Histogram) == 0 {
			t.Errorf("GET /api/insights/rework?rework=pushes = %+v, want the pushes metric with weeks and a histogram", got)
		}
	})
}
