package web_test

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/web"
	"github.com/O-Marsters-1997/command-center/internal/web/htmltest"
	"github.com/O-Marsters-1997/command-center/internal/web/view"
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
	if err := store.RecordReadings(t.Context(), []agentlog.Reading{older, newer}); err != nil {
		t.Fatalf("RecordReadings: %v", err)
	}

	server := newServer(store, observedAt.Add(45*time.Second))
	gauges := railJSON(t, server, "/api/rail").Gauges
	if len(gauges) != 2 {
		t.Fatalf("rail gauges = %d, want 2", len(gauges))
	}
	for i, want := range []struct {
		label     string
		pct       int
		noReading bool
	}{
		{label: "five-hour", pct: 42},
		{label: "weekly", noReading: true},
	} {
		if got := gauges[i]; got.Label != want.label || got.Pct != want.pct || got.NoReading != want.noReading {
			t.Errorf("gauge %d = {%q %d%% noReading=%t}, want {%q %d%% noReading=%t}",
				i, got.Label, got.Pct, got.NoReading, want.label, want.pct, want.noReading)
		}
	}
}

func testRailStaleReading(t *testing.T) {
	t.Parallel()

	store := seededStore(t, testNow)
	reading := agentlog.Reading{
		Window: agentlog.FiveHour, Utilization: 0.42,
		ResetsAt: testNow.Add(time.Hour), At: testNow.Add(-3 * time.Hour),
	}
	if err := store.RecordReadings(t.Context(), []agentlog.Reading{reading}); err != nil {
		t.Fatalf("RecordReadings: %v", err)
	}

	server := newServer(store, testNow)
	gauge := railJSON(t, server, "/api/rail").Gauges[0]
	if !gauge.Stale || gauge.Pct != 42 || !gauge.ReadAt.Equal(reading.At) {
		t.Errorf("stale gauge = {stale=%t %d%% read %s}, want stale 42%% read %s",
			gauge.Stale, gauge.Pct, gauge.ReadAt, reading.At)
	}
}

func testInsightsNoReading(t *testing.T) {
	t.Parallel()

	server := newServer(seededStore(t, testNow), testNow)
	var page struct {
		Limits []view.Gauge `json:"limits"`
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
	if err := store.RecordReadings(t.Context(), []agentlog.Reading{reading}); err != nil {
		t.Fatalf("RecordReadings: %v", err)
	}

	server := newServer(store, observedAt.Add(45*time.Second))
	first, second := railJSON(t, server, "/api/rail").Gauges, railJSON(t, server, "/api/rail").Gauges
	if len(first) != 2 {
		t.Fatalf("rail gauges = %d, want 2", len(first))
	}
	if diff := cmp.Diff(first, second); diff != "" {
		t.Errorf("GET /rail gauges changed between polls (-first +second):\n%s", diff)
	}
}

func testLayoutSpendLimitNotice(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name        string
		utilization float64
		wantPaused  bool
	}{
		{name: "above limit", utilization: 0.82, wantPaused: true},
		{name: "below limit", utilization: 0.50},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			observedAt := testNow
			store := seededStore(t, observedAt)
			reading := agentlog.Reading{
				Window: agentlog.FiveHour, Utilization: tt.utilization,
				ResetsAt: observedAt.Add(time.Hour), At: observedAt,
			}
			if err := store.RecordReadings(t.Context(), []agentlog.Reading{reading}); err != nil {
				t.Fatalf("RecordReadings: %v", err)
			}

			server := web.NewServer(web.Deps{
				Logger: slog.New(slog.DiscardHandler), Store: store,
				Clock: fixedClock(observedAt.Add(45 * time.Second)), SpendLimit5h: 80,
			})
			notices := htmltest.Parse(t, renderPath(t, server, "/repos/acme/alpha")).One(t, "#notices")
			if paused := strings.Contains(notices.Text(), "spawning paused"); paused != tt.wantPaused {
				t.Errorf("GET /tickets notices = %q, paused %v, want %v", notices.Text(), paused, tt.wantPaused)
			}
		})
	}
}
