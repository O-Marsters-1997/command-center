package web_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/usagetest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func testRailLatestReading(t *testing.T) {
	t.Parallel()

	observedAt := testNow
	store := seededStore(t, observedAt)

	older := agentlog.Reading{
		Window: agentlog.FiveHour, Utilization: 0.10,
		ResetsAt: observedAt.Add(time.Hour), At: observedAt.Add(-time.Hour),
	}
	newer := agentlog.Reading{
		Window: agentlog.FiveHour, Utilization: 0.42,
		ResetsAt: observedAt.Add(2 * time.Hour), At: observedAt,
	}
	usagetest.Readings(t, cctest.Pool(store), older, newer)

	server := newServer(store, observedAt.Add(45*time.Second))
	limits := railJSON(t, server, "/api/rail").Limits
	want := []view.Limit{
		{Label: "Five-hour", Pct: 42, Value: "42%", Reset: "Resets in 1h 59m"},
		{Label: "Weekly", Value: "no reading"},
	}
	if diff := cmp.Diff(want, limits); diff != "" {
		t.Errorf("rail limits mismatch (-want +got):\n%s", diff)
	}
}

func testRailStaleReading(t *testing.T) {
	t.Parallel()

	store := seededStore(t, testNow)
	reading := agentlog.Reading{
		Window: agentlog.FiveHour, Utilization: 0.42,
		ResetsAt: testNow.Add(time.Hour), At: testNow.Add(-3 * time.Hour),
	}
	usagetest.Readings(t, cctest.Pool(store), reading)

	server := newServer(store, testNow)
	limit := railJSON(t, server, "/api/rail").Limits[0]
	if limit.Pct != 42 || limit.Value != "42% · read 3h ago" {
		t.Errorf("stale limit = {%d%% %q}, want 42%% and %q", limit.Pct, limit.Value, "42% · read 3h ago")
	}
}

func testInsightsNoReading(t *testing.T) {
	t.Parallel()

	server := newServer(seededStore(t, testNow), testNow)
	var page struct {
		Limits []viewkit.Gauge `json:"limits"`
	}
	if err := json.Unmarshal([]byte(renderPath(t, server, "/api/insights")), &page); err != nil {
		t.Fatalf("GET /api/insights: decode: %v", err)
	}
	if len(page.Limits) == 0 {
		t.Fatal("GET /api/insights limits = none, want one per window")
	}
	for _, g := range page.Limits {
		if !g.NoReading || g.Pct != 0 {
			t.Errorf("GET /api/insights limit %q = %+v, want no reading", g.Label, g)
		}
	}
}

func testRailGaugesStable(t *testing.T) {
	t.Parallel()

	observedAt := testNow
	store := seededStore(t, observedAt)
	reading := agentlog.Reading{
		Window: agentlog.SevenDay, Utilization: 0.19,
		ResetsAt: observedAt.Add(24 * time.Hour), At: observedAt,
	}
	usagetest.Readings(t, cctest.Pool(store), reading)

	server := newServer(store, observedAt.Add(45*time.Second))
	first, second := railJSON(t, server, "/api/rail").Limits, railJSON(t, server, "/api/rail").Limits
	if len(first) != 2 {
		t.Fatalf("rail limits = %d, want 2", len(first))
	}
	if diff := cmp.Diff(first, second); diff != "" {
		t.Errorf("GET /rail limits changed between polls (-first +second):\n%s", diff)
	}
}
