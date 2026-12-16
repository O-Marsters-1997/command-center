package web_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func railStore(t *testing.T, withWorktree bool) *storepkg.Store {
	t.Helper()
	st := track(t, openStore(t), named("repo")...)
	tickets := []storepkg.Ticket{
		{URL: "sandbox://CC-1", Repo: "repo", Branch: "one", Feature: "project:billing"},
		{
			URL: "sandbox://CC-2", Repo: "repo", Branch: "two", Feature: "project:billing",
			BlockedBy: []string{"sandbox://CC-1"},
		},
		{URL: "sandbox://CC-3", Repo: "repo", Branch: "three", Feature: "project:billing"},
	}
	reconciletest.Tickets(t, st, tickets...)
	dispositionAsPushed(t, st, "sandbox://CC-1", testNow)
	reconciletest.Run(t, st, reconciletest.RunOpts{
		TicketURL: "sandbox://CC-3", Kind: "agent", PromptHash: "hash-3",
		Pgid: 222, StartedAt: testNow, LogPath: "/state/runs/3.jsonl",
	})
	obs := derive.Observation{
		ObservedAt: testNow,
		Runs:       map[derive.TicketURL]derive.RunObservation{"sandbox://CC-3": {Alive: true}},
		PRs: map[derive.BranchRef]derive.PR{branchRef("repo", "one"): {
			Number: 1, State: derive.Merged, Title: "Billing export", URL: "https://github.com/acme/web/pull/1",
		}},
	}
	if withWorktree {
		obs.Worktrees = map[derive.BranchRef]string{branchRef("repo", "one"): "/wt/one"}
	}
	if err := st.SaveObservation(t.Context(), obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st
}

func railJSON(t *testing.T, server http.Handler, target string) view.Rail {
	t.Helper()
	rec := do(t, server, http.MethodGet, target, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200: %s", target, rec.Code, rec.Body)
	}
	var rail view.Rail
	if err := json.Unmarshal([]byte(rec.Body), &rail); err != nil {
		t.Fatalf("GET %s: decode: %v", target, err)
	}
	return rail
}

func railRows(rail view.Rail, key view.RailGroupKey) []view.RailRow {
	for _, g := range rail.Groups {
		if g.Key == key {
			return g.Rows
		}
	}
	return nil
}

func railHealth(t *testing.T, store *storepkg.Store, now time.Time) view.RailHealth {
	t.Helper()
	return railJSON(t, newServer(store, now), "/api/rail").Health
}

func removeWorktreeForm() url.Values {
	return url.Values{"verb": {"remove-worktree"}, "ticket": {"sandbox://CC-1"}, "from": {"rail"}}
}

func TestRail(t *testing.T) {
	t.Parallel()

	t.Run("drops a settled ticket once its worktree is gone", func(t *testing.T) {
		t.Parallel()
		with := railRows(railJSON(t, newServer(railStore(t, true), testNow), "/api/rail"), view.RailDone)
		if len(with) != 1 {
			t.Fatalf("done rows = %d, want 1", len(with))
		}
		if got := with[0]; got.Title != "Billing export" || got.Trail != "#CC-1" {
			t.Errorf("done row = {title %q trail %q}, want the merged PR's title and #CC-1", got.Title, got.Trail)
		}
		bare := railJSON(t, newServer(railStore(t, false), testNow), "/api/rail")
		if without := railRows(bare, view.RailDone); len(without) != 0 {
			t.Errorf("done rows without a worktree = %d, want 0", len(without))
		}
	})

	t.Run("marks the open session current", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Alive: true})
		rail := railJSON(t, newServer(st, testNow), "/api/rail?current=/s/acme/web/1&collapsed=1")

		var current int
		for _, g := range rail.Groups {
			for _, row := range g.Rows {
				if row.Current {
					current++
				}
			}
		}
		if current != 1 || !rail.Collapsed {
			t.Errorf("current rows = %d, collapsed = %t, want 1, true", current, rail.Collapsed)
		}
	})

	t.Run("shows a loop error", func(t *testing.T) {
		t.Parallel()
		st := railStore(t, true)
		tickErr := storepkg.TickError{At: testNow.Add(time.Second), Message: "gh exploded"}
		if err := st.RecordTickError(t.Context(), tickErr.At, tickErr.Message); err != nil {
			t.Fatalf("RecordTickError: %v", err)
		}
		got, ok := railHealth(t, st, testNow).Error.Get()
		if !ok || got.Message != "gh exploded" {
			t.Errorf("health error = %+v, %t, want gh exploded", got, ok)
		}
	})

	t.Run("an empty needs-you group is absent", func(t *testing.T) {
		t.Parallel()
		now := testNow
		rail := railJSON(t, newServer(shellStore(t, &now, ""), now), "/api/rail")
		if got := railRows(rail, view.RailNeedsYou); len(got) != 0 {
			t.Errorf("needs you = %+v, want none", got)
		}
	})

	t.Run("marks the nav item of the current page", func(t *testing.T) {
		t.Parallel()
		nav := railJSON(t, newServer(railStore(t, true), testNow), "/api/rail?current=/insights").Nav
		var current []string
		for _, item := range nav.Items {
			if item.Current {
				current = append(current, item.Label)
			}
		}
		if !slices.Equal(current, []string{"Insights"}) || !nav.Unscoped {
			t.Errorf("nav on /insights = current %q unscoped %t, want Insights alone, unscoped", current, nav.Unscoped)
		}
		var foot []string
		for _, item := range nav.Foot {
			foot = append(foot, item.Label)
		}
		if !slices.Equal(foot, []string{"Activity", "Settings", "Shortcuts"}) {
			t.Errorf("nav foot = %q, want Activity, Settings and Shortcuts", foot)
		}
	})

	t.Run("narrows to the project in the current URL", testRailProjectScope)
	t.Run("renders the latest stored reading", testRailLatestReading)
	t.Run("gauges survive a repeated poll", testRailGaugesStable)
	t.Run("a stale reading says so", testRailStaleReading)
	t.Run("insights limits say no reading", testInsightsNoReading)

	t.Run("the observe chip reads stale at sixty seconds", func(t *testing.T) {
		t.Parallel()
		observedAt := testNow
		for _, tt := range []struct {
			name string
			age  time.Duration
			want bool
		}{
			{name: "fresh", age: 2 * time.Second},
			{name: "a normal tick gap", age: 40 * time.Second},
			{name: "at sixty", age: 60 * time.Second, want: true},
			{name: "well past", age: 5 * time.Minute, want: true},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				got := railHealth(t, shellStore(t, &observedAt, ""), observedAt.Add(tt.age))
				if got.Stale != tt.want || got.Observe.Stamp != observedAt.UTC().Format(time.RFC3339) {
					t.Errorf("health at %s = stale %t stamp %q, want stale %t", tt.age, got.Stale, got.Observe.Stamp, tt.want)
				}
			})
		}
		t.Run("no observation", func(t *testing.T) {
			t.Parallel()
			if got := railHealth(t, shellStore(t, nil, ""), observedAt); !got.Stale || got.Observe.Stamp != "" {
				t.Errorf("health with no observation = stale %t stamp %q, want stale and no stamp", got.Stale, got.Observe.Stamp)
			}
		})
	})

	t.Run("the age carries the absolute instant", func(t *testing.T) {
		t.Parallel()
		health := railHealth(t, seededStore(t, testNow), testNow.Add(90*time.Second))
		got, ok := health.Error.Get()
		if !ok || got.Age.Stamp != "2026-08-20T12:00:15Z" {
			t.Errorf("health error = %+v, %t, want the tick error stamped 2026-08-20T12:00:15Z", got, ok)
		}
	})

	t.Run("the tick error opens only on a failed tick", func(t *testing.T) {
		t.Parallel()
		observedAt := testNow
		fresh := railHealth(t, shellStore(t, &observedAt, ""), observedAt.Add(2*time.Second))
		if fresh.Error.IsSome() {
			t.Errorf("health with no failed tick = %+v, want no error", fresh.Error)
		}
		failed := railHealth(t, shellStore(t, &observedAt, "gh is unavailable"), observedAt.Add(45*time.Second))
		if got, ok := failed.Error.Get(); !ok || got.Message != "gh is unavailable" {
			t.Errorf("health after a failed tick = %+v, %t, want gh is unavailable", got, ok)
		}
	})

	t.Run("the tick error closes once a tick succeeds", func(t *testing.T) {
		t.Parallel()
		observedAt := testNow
		store := shellStore(t, &observedAt, "")
		tickErr := storepkg.TickError{At: observedAt.Add(-30 * time.Second), Message: "gh is unavailable"}
		if err := store.RecordTickError(t.Context(), tickErr.At, tickErr.Message); err != nil {
			t.Fatalf("RecordTickError: %v", err)
		}
		if got := railHealth(t, store, observedAt.Add(2*time.Second)).Error; got.IsSome() {
			t.Errorf("health after recovery = %+v, want no error", got)
		}
	})

	t.Run("a queued removal shows on the done row's trail", func(t *testing.T) {
		t.Parallel()
		server := newServer(railStore(t, true), testNow)

		do(t, server, http.MethodPost, "/api/verb", req{Form: removeWorktreeForm()})

		rows := railRows(railJSON(t, server, "/api/rail"), view.RailDone)
		if len(rows) != 1 || rows[0].Trail != "Settle queued" {
			t.Errorf("done rows after POST /verb = %+v, want one with the queued removal as its trail", rows)
		}
	})

	t.Run("a verb by handle asking for JSON answers the queued intent and is waitable", func(t *testing.T) {
		t.Parallel()
		server := newServer(railStore(t, true), testNow)

		form := removeWorktreeForm()
		form.Set("ticket", "repo#CC-1")
		jsonHeader := http.Header{"Accept": {"application/json"}}
		rec := do(t, server, http.MethodPost, "/api/verb", req{Form: form, Header: jsonHeader})
		var queued view.Queued
		if err := json.Unmarshal([]byte(rec.Body), &queued); err != nil || rec.Code != http.StatusOK || queued.Intent == 0 {
			t.Fatalf("POST /api/verb by handle = %d %q, want 200 with an intent", rec.Code, rec.Body)
		}

		wait := do(t, server, http.MethodGet, "/api/intents/"+strconv.FormatInt(queued.Intent, 10), req{})
		var got view.IntentWait
		if err := json.Unmarshal([]byte(wait.Body), &got); err != nil || got.Phase != derive.PhaseQueued {
			t.Errorf("GET /api/intents = %d %q, want phase queued", wait.Code, wait.Body)
		}
	})

	t.Run("a rail removal nudges the loop", func(t *testing.T) {
		t.Parallel()
		var nudged atomic.Bool
		server := openNudgingServer(railStore(t, true), func() { nudged.Store(true) })

		do(t, server, http.MethodPost, "/api/verb", req{Form: removeWorktreeForm()})

		if !nudged.Load() {
			t.Error("POST /api/verb did not nudge the loop")
		}
	})
}
