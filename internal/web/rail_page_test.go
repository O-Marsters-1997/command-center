package web_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/store/storetest"
	"github.com/O-Marsters-1997/command-center/internal/web/htmltest"
	"github.com/O-Marsters-1997/command-center/internal/web/view"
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
	storetest.Tickets(t, st, tickets...)
	dispositionAsPushed(t, st, "sandbox://CC-1", testNow)
	storetest.Run(t, st, storetest.RunOpts{
		TicketURL: "sandbox://CC-3", Kind: "agent", PromptHash: "hash-3",
		Pgid: 222, StartedAt: testNow, LogPath: "/state/runs/3.jsonl",
	})
	obs := plan.Observation{
		ObservedAt: testNow,
		Runs:       map[plan.TicketURL]plan.RunObservation{"sandbox://CC-3": {Alive: true}},
		PRs: map[plan.BranchRef]plan.PR{branchRef("repo", "one"): {
			Number: 1, State: plan.Merged, Title: "Billing export", URL: "https://github.com/acme/web/pull/1",
		}},
	}
	if withWorktree {
		obs.Worktrees = map[plan.BranchRef]string{branchRef("repo", "one"): "/wt/one"}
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

func protectedRailItems(rail view.Rail) int {
	items := slices.Clone(rail.NeedsYou)
	for _, f := range rail.Features {
		items = slices.Concat(items, f.Working, f.Waiting)
	}
	return len(slices.DeleteFunc(items, func(it view.RailItem) bool { return !it.Protected }))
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
		with := railJSON(t, newServer(railStore(t, true), testNow), "/api/rail").Settled.Items
		if len(with) != 1 {
			t.Fatalf("settled items = %d, want 1", len(with))
		}
		if got := with[0]; got.Verb != plan.VerbRemoveWorktree || got.Title != "Billing export" ||
			got.PRURL != "https://github.com/acme/web/pull/1" {
			t.Errorf("settled item = {verb %q title %q pr %q}, want remove-worktree on the merged PR",
				got.Verb, got.Title, got.PRURL)
		}
		if without := railJSON(t, newServer(railStore(t, false), testNow), "/api/rail").Settled.Items; len(without) != 0 {
			t.Errorf("settled items without a worktree = %d, want 0", len(without))
		}
	})

	t.Run("keeps the closed set and selection from the request", func(t *testing.T) {
		t.Parallel()
		st, _ := sessionStore(t, sessionRunOpts{Kind: "agent", Alive: true})
		rail := railJSON(t, newServer(st, testNow), "/api/rail?current=/s/acme/web/1&closed=feature:checkout")

		var checkout *view.RailFeature
		var selected int
		for i, f := range rail.Features {
			if f.Key == "feature:checkout" {
				checkout = &rail.Features[i]
			}
			for _, item := range slices.Concat(f.Working, f.Waiting) {
				if item.Selected {
					selected++
				}
			}
		}
		if checkout == nil || checkout.Open {
			t.Errorf("checkout feature = %+v, want present and closed", checkout)
		}
		if selected != 1 {
			t.Errorf("selected items = %d, want 1", selected)
		}
	})

	t.Run("shows a loop error", func(t *testing.T) {
		t.Parallel()
		st := railStore(t, true)
		tickErr := storepkg.TickError{At: testNow.Add(time.Second), Message: "gh exploded"}
		if err := st.RecordTickError(t.Context(), tickErr); err != nil {
			t.Fatalf("RecordTickError: %v", err)
		}
		got, ok := railHealth(t, st, testNow).Error.Get()
		if !ok || got.Message != "gh exploded" {
			t.Errorf("health error = %+v, %t, want gh exploded", got, ok)
		}
	})

	t.Run("a query narrows and forces open", func(t *testing.T) {
		t.Parallel()
		server := newServer(railStore(t, true), testNow)
		rail := railJSON(t, server, "/api/rail?q=billing&closed=feature:project:billing&closed=settled")
		if rail.Query != "billing" || !rail.Settled.Open || len(rail.Features) != 1 || !rail.Features[0].Open {
			t.Errorf("GET /api/rail?q=billing = query %q settled open %t features %+v, want everything forced open",
				rail.Query, rail.Settled.Open, rail.Features)
		}
		plain := railJSON(t, server, "/api/rail?closed=feature:project:billing")
		if plain.Query != "" || plain.Features[0].Open {
			t.Errorf("unqueried rail = query %q first feature open %t, want the closed set kept",
				plain.Query, plain.Features[0].Open)
		}
	})

	t.Run("a query with no match anywhere is empty and echoed", func(t *testing.T) {
		t.Parallel()
		rail := railJSON(t, newServer(railStore(t, true), testNow), "/api/rail?q=zzzz")
		if rail.Query != "zzzz" || len(rail.NeedsYou)+len(rail.Features)+len(rail.Settled.Items) != 0 {
			t.Errorf("GET /api/rail?q=zzzz = %+v, want an echoed query and no rows", rail)
		}
	})

	t.Run("a needs-you card carries the reason before the last line", func(t *testing.T) {
		t.Parallel()
		failed, _ := sessionStoreEnding(t, sessionRunOpts{
			Kind: "agent", Prompt: "p", KeepPrompt: true, Outcome: plan.OutcomeFailed,
			LastMessage: option.Some("Tests are red."),
		})
		if err := failed.AppendEvent(t.Context(), storepkg.Event{
			At: testNow, TicketURL: sessionTicket, Kind: storepkg.EventRunDisposed,
		}); err != nil {
			t.Fatalf("AppendEvent(%q): %v", sessionTicket, err)
		}
		needs := railJSON(t, newServer(failed, testNow), "/api/rail").NeedsYou
		if len(needs) != 1 || needs[0].Detail == "" || needs[0].Last != "Tests are red." {
			t.Errorf("needs you = %+v, want one card with a reason and the last line", needs)
		}
	})

	t.Run("an empty needs-you section is absent", func(t *testing.T) {
		t.Parallel()
		now := testNow
		if got := railJSON(t, newServer(shellStore(t, &now, ""), now), "/api/rail").NeedsYou; len(got) != 0 {
			t.Errorf("needs you = %+v, want none", got)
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
		if err := store.RecordTickError(t.Context(), tickErr); err != nil {
			t.Fatalf("RecordTickError: %v", err)
		}
		if got := railHealth(t, store, observedAt.Add(2*time.Second)).Error; got.IsSome() {
			t.Errorf("health after recovery = %+v, want no error", got)
		}
	})

	t.Run("the scope menu counts running tickets and omits zero", func(t *testing.T) {
		t.Parallel()
		now := testNow
		for _, tt := range []struct {
			name  string
			store func(*testing.T) *storepkg.Store
			want  []string
		}{
			{
				name: "one running",
				store: func(t *testing.T) *storepkg.Store {
					t.Helper()
					return detailStore(t, writeLog(t, 1), now, now)
				},
				want: []string{"1 running"},
			},
			{
				name: "idle",
				store: func(t *testing.T) *storepkg.Store {
					t.Helper()
					return shellStore(t, &now, "")
				},
			},
			{name: "a run whose row reads base gone", store: baseGoneLiveStore, want: []string{"1 running"}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				page := htmltest.Parse(t, renderPath(t, newServer(tt.store(t), now), "/repos/acme/alpha"))
				var got []string
				for _, n := range page.Find("[data-scope-menu] summary .rail-count") {
					got = append(got, n.Text())
				}
				if diff := cmp.Diff(tt.want, got); diff != "" {
					t.Errorf("GET /insights scope counts mismatch (-want +got):\n%s", diff)
				}
			})
		}
	})

	t.Run("a queued verb keeps its refusal and drops the settled row", func(t *testing.T) {
		t.Parallel()
		st := railStore(t, true)
		if err := st.AppendEvent(t.Context(), storepkg.Event{
			At: testNow, TicketURL: "sandbox://CC-1", Kind: storepkg.EventRemoveWorktreeRefused, Detail: "worktree is dirty",
		}); err != nil {
			t.Fatalf("AppendEvent(%q): %v", "sandbox://CC-1", err)
		}
		server := newServer(st, testNow)

		before := railJSON(t, server, "/api/rail").Settled.Items
		if len(before) != 1 || !strings.Contains(before[0].Refusal, "worktree is dirty") {
			t.Fatalf("settled before the verb = %+v, want one row carrying the refusal", before)
		}

		do(t, server, http.MethodPost, "/verb", req{Form: removeWorktreeForm()})
		if after := railJSON(t, server, "/api/rail").Settled.Items; len(after) != 0 {
			t.Errorf("settled after POST /verb = %+v, want the row gone", after)
		}
	})

	t.Run("a rail removal nudges the loop", func(t *testing.T) {
		t.Parallel()
		var nudged atomic.Bool
		server := openNudgingServer(railStore(t, true), func() { nudged.Store(true) })

		do(t, server, http.MethodPost, "/verb", req{Form: removeWorktreeForm()})

		if !nudged.Load() {
			t.Error("POST /verb did not nudge the loop")
		}
	})
}

func baseGoneLiveStore(t *testing.T) *storepkg.Store {
	t.Helper()
	ctx := t.Context()
	store := openStore(t)
	blocker := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "repo", Branch: "cc-1"}
	dependent := storepkg.Ticket{URL: "sandbox://CC-2", Repo: "repo", Branch: "cc-2", BlockedBy: []string{blocker.URL}}
	storetest.Tickets(t, store, blocker, dependent)
	storetest.Run(t, store, storetest.RunOpts{
		TicketURL: dependent.URL, Kind: "agent", BaselineSHA: "basesha1234", PromptHash: "hash-1",
		Pgid: 4242, StartedAt: testNow, LogPath: "/logs/run.jsonl",
	})
	obs := plan.Observation{
		ObservedAt: testNow,
		Runs:       map[plan.TicketURL]plan.RunObservation{plan.TicketURL(dependent.URL): {Alive: true}},
		PRs:        map[plan.BranchRef]plan.PR{{Branch: "cc-1"}: {State: plan.Closed}},
	}
	if err := store.SaveObservation(ctx, obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return store
}
