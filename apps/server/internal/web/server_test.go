package web_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published/publishedtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

func seededRunning(t *testing.T) *storepkg.Store {
	t.Helper()

	store := seededStore(t, testNow)
	reconciletest.Run(t, store, reconciletest.RunOpts{
		TicketURL: "sandbox://CC-1", Kind: "agent", PromptHash: "hash-1",
		Pgid: 4242, StartedAt: testNow, LogPath: "/state/runs/1.jsonl",
		Alive: true, ObservedAt: testNow,
	})
	return store
}

func seededFailed(t *testing.T) *storepkg.Store {
	t.Helper()

	store := seededStore(t, testNow)
	reconciletest.Run(t, store, reconciletest.RunOpts{
		TicketURL: "sandbox://CC-1", Kind: "agent", PromptHash: "hash-1",
		Pgid: 4242, StartedAt: testNow, LogPath: "/state/runs/1.jsonl",
		Outcome: option.Some(derive.OutcomeFailed), ExitCode: option.Some(1), EndedAt: testNow,
	})
	return store
}

func seededQueued(t *testing.T) *storepkg.Store {
	t.Helper()

	store := seededStore(t, testNow)
	if err := store.QueueLaunch(t.Context(), storepkg.LaunchRequest{
		Ticket: "sandbox://CC-1", PromptHash: "hash-1", Group: "group-1", Workflow: reconciletest.DefaultRef, At: testNow,
	}); err != nil {
		t.Fatalf("QueueLaunchIntent: %v", err)
	}
	if err := store.ApplyLaunches(t.Context(), testNow); err != nil {
		t.Fatalf("ApplyLaunchIntents: %v", err)
	}
	return store
}

func seededStore(t *testing.T, observedAt time.Time) *storepkg.Store {
	t.Helper()

	ctx := t.Context()
	store := openStore(t)
	tickets := []storepkg.Ticket{
		{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first"},
		{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2-second", BlockedBy: []string{"sandbox://CC-1"}},
	}
	reconciletest.Tickets(t, store, tickets...)

	obs := derive.Observation{
		ObservedAt: observedAt,
		PRs:        map[derive.BranchRef]derive.PR{},
		Worktrees:  map[derive.BranchRef]string{branchRef("cc-sandbox", "cc-1-first"): "/repos/cc-sandbox-cc-1-first"},
	}
	if err := store.SaveObservation(ctx, obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	tickErr := storepkg.TickError{At: observedAt.Add(15 * time.Second), Message: "observe: gh pr list: exit status 1"}
	if err := store.RecordTickError(ctx, tickErr.At, tickErr.Message); err != nil {
		t.Fatalf("RecordTickError: %v", err)
	}
	return store
}

func seededStoreAtTestNow(t *testing.T) *storepkg.Store {
	t.Helper()
	return seededStore(t, testNow)
}

func pendingMutationIntentCount(t *testing.T, store *storepkg.Store) int {
	t.Helper()
	byTicket, err := store.PendingIntentsByTicket(t.Context())
	if err != nil {
		t.Fatalf("PendingIntents: %v", err)
	}
	count := 0
	for _, intents := range byTicket {
		count += len(intents)
	}
	edits, err := store.PendingEditTicketIntents(t.Context())
	if err != nil {
		t.Fatalf("PendingEditTicketIntents: %v", err)
	}
	return count + len(edits)
}

var mutationRoutes = []struct {
	name   string
	target string
	form   url.Values
	seed   func(*testing.T) *storepkg.Store
}{
	{name: "launch", target: "/api/launch?ticket=sandbox://CC-1", seed: seededStoreAtTestNow},
	{name: "verb", target: "/api/verb?verb=kill&ticket=sandbox://CC-1", seed: seededRunning},
	{name: "ticket", target: "/api/ticket", form: url.Values{
		"ticket": {"sandbox://CC-2"}, "branch": {"cc-2-second"},
	}, seed: seededStoreAtTestNow},
	{name: "launch/open", target: "/api/launch/open", form: url.Values{"feature": {"x"}}, seed: openStore},
	{name: "feature import", target: "/api/features/project:x/import", seed: openStore},
}

func TestServer(t *testing.T) {
	t.Parallel()

	t.Run("unknown api paths are 404", func(t *testing.T) {
		t.Parallel()
		server := newServer(seededStore(t, testNow), testNow)
		for _, tt := range []struct{ method, path string }{
			{http.MethodGet, "/api/nope"},
			{http.MethodGet, "/api/confirm?verb=kill&ticket=sandbox://CC-1"},
			{http.MethodGet, "/api/ticket/" + url.PathEscape("sandbox://CC-1") + "/detail"},
			{http.MethodGet, "/api/import"},
		} {
			t.Run(tt.method+" "+tt.path, func(t *testing.T) {
				t.Parallel()
				if got := do(t, server, tt.method, tt.path, req{}); got.Code != http.StatusNotFound {
					t.Errorf("%s %s status = %d, want 404", tt.method, tt.path, got.Code)
				}
			})
		}
	})

	t.Run("pages serve without a cookie", func(t *testing.T) {
		t.Parallel()
		server := newServer(seededStore(t, testNow), testNow)
		if got := do(t, server, http.MethodGet, "/repos/acme/alpha", req{}); got.Code != http.StatusOK {
			t.Errorf("GET /tickets without a cookie status = %d, want 200", got.Code)
		}
	})

	t.Run("a server error hides its cause and logs it", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		var logs bytes.Buffer
		module := reconcile.New(st, usage.New(cctest.Pool(st), nil), config.Config{}, reconciletest.BuiltinSource())
		server := web.NewServer(web.Deps{
			Logger:    slog.New(slog.NewTextHandler(&logs, nil)),
			Reconcile: module, Clock: fixedClock(testNow), Board: publishedtest.Board(t, module, testNow),
		})
		if err := st.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		rec := do(t, server, http.MethodGet, "/api/tickets", req{})
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("GET /tickets on a closed store status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body, "closed") {
			t.Errorf("GET /tickets 500 body = %q, want the cause hidden", rec.Body)
		}
		if !strings.Contains(logs.String(), "level=ERROR") || !strings.Contains(logs.String(), "closed") {
			t.Errorf("GET /tickets 500 log = %q, want an error naming the cause", logs.String())
		}
	})

	t.Run("a store failure in a verb is a 500 with a generic body", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		server := newServer(st, testNow)
		if err := st.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		rec := do(t, server, http.MethodPost, "/api/repos/track", req{Form: url.Values{"repo": {"acme/alpha"}}})
		if rec.Code != http.StatusInternalServerError || strings.TrimSpace(rec.Body) != "internal error" {
			t.Errorf("POST /api/repos/track on a closed store = %d %q, want 500 \"internal error\"", rec.Code, rec.Body)
		}
	})

	t.Run("bad input is a 400 with the mapped message", func(t *testing.T) {
		t.Parallel()
		server := newServer(openStore(t), testNow)
		for path, want := range map[string]string{
			"/api/launch/candidates.json?ticket=sandbox://GHOST": "unknown ticket",
			"/api/launch/candidates.json":                        "invalid request",
		} {
			rec := do(t, server, http.MethodGet, path, req{})
			if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body) != want {
				t.Errorf("GET %s = %d %q, want 400 %q", path, rec.Code, rec.Body, want)
			}
		}
	})

	for _, route := range mutationRoutes {
		t.Run(route.name+" checks the origin", func(t *testing.T) {
			t.Parallel()
			for _, tc := range []struct {
				name, origin string
				wantStatus   int
				wantIntents  int
			}{
				{name: "foreign", origin: "http://evil.example", wantStatus: http.StatusForbidden},
				{name: "missing", origin: "-", wantStatus: http.StatusSeeOther, wantIntents: 1},
				{name: "same", wantStatus: http.StatusSeeOther, wantIntents: 1},
			} {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()
					store := route.seed(t)
					before := pendingMutationIntentCount(t, store)
					beforeTickets, err := store.Tickets(t.Context())
					if err != nil {
						t.Fatalf("Tickets(before POST %s): %v", route.target, err)
					}

					got := do(t, newServer(store, testNow), http.MethodPost, route.target, req{
						Form: route.form, Origin: tc.origin,
					})
					if got.Code != tc.wantStatus {
						t.Errorf("POST %s origin %s status = %d, want %d", route.target, tc.name, got.Code, tc.wantStatus)
					}
					if after := pendingMutationIntentCount(t, store); after != before+tc.wantIntents {
						t.Errorf("POST %s origin %s pending intents = %d, want %d", route.target, tc.name, after, before+tc.wantIntents)
					}
					afterTickets, err := store.Tickets(t.Context())
					if err != nil {
						t.Fatalf("Tickets(after POST %s): %v", route.target, err)
					}
					if diff := cmp.Diff(beforeTickets, afterTickets); diff != "" {
						t.Errorf("POST %s changed tickets before reconciliation (-before +after):\n%s", route.target, diff)
					}
				})
			}
		})

		t.Run(route.name+" refuses a wrong method", func(t *testing.T) {
			t.Parallel()
			server := newServer(openStore(t), testNow)
			if got := do(t, server, http.MethodPut, route.target, req{}); got.Code != http.StatusMethodNotAllowed {
				t.Errorf("PUT %s status = %d, want 405", route.target, got.Code)
			}
		})
	}

	t.Run("serves the stylesheet from the assets it is given", func(t *testing.T) {
		t.Parallel()
		server := web.NewServer(web.Deps{
			Logger: slog.New(slog.DiscardHandler), Clock: fixedClock(testNow),
			Reconcile: reconcile.New(openStore(t), nil, config.Config{}, reconciletest.BuiltinSource()),
			Assets:    fstest.MapFS{"app.css": {Data: []byte("body{}")}},
		})

		got := do(t, server, http.MethodGet, "/assets/app.css", req{})
		if got.Code != http.StatusOK {
			t.Fatalf("GET /assets/app.css status = %d, want 200", got.Code)
		}
		if contentType := got.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/css") {
			t.Errorf("GET /assets/app.css Content-Type = %q, want text/css", contentType)
		}
	})

}
