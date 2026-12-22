package web_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestLaunchOpen(t *testing.T) {
	t.Parallel()

	t.Run("a feature queues its import, nudges the loop and redirects to its launch page", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		var nudged atomic.Bool
		server := openNudgingServer(store, func() { nudged.Store(true) })

		response := do(t, server, http.MethodPost, "/api/launch/open", req{Form: url.Values{"feature": {"project:x"}}})
		if response.Code != http.StatusSeeOther || response.Location != "/f/project:x/launch" {
			t.Fatalf("POST /api/launch/open = %d %q, want 303 /f/project:x/launch", response.Code, response.Location)
		}
		if !nudged.Load() {
			t.Error("POST /api/launch/open did not nudge the loop")
		}
		pending, err := store.PendingIntents(t.Context(), "import")
		if err != nil {
			t.Fatalf("PendingVerbIntents(import): %v", err)
		}
		if len(pending) != 1 || pending[0].Ticket != "project:x" {
			t.Errorf("pending import intents = %+v, want one for project:x", pending)
		}
	})

	t.Run("a ticket slice redirects to the picker without importing or nudging", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		reconciletest.Tickets(t, store,
			storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first", Feature: "project:x"},
		)
		var nudged atomic.Bool
		server := openNudgingServer(store, func() { nudged.Store(true) })

		response := do(t, server, http.MethodPost, "/api/launch/open", req{Form: url.Values{"ticket": {"sandbox://CC-1"}}})
		if want := "/launch?ticket=sandbox%3A%2F%2FCC-1"; response.Code != http.StatusSeeOther || response.Location != want {
			t.Fatalf("POST /api/launch/open ticket=CC-1 = %d %q, want 303 %q", response.Code, response.Location, want)
		}
		if nudged.Load() {
			t.Error("POST /api/launch/open with tickets nudged the loop, want no nudge")
		}
	})

	t.Run("an unknown ticket is a bad request", func(t *testing.T) {
		t.Parallel()
		response := do(t, newServer(openStore(t), testNow), http.MethodPost, "/api/launch/open",
			req{Form: url.Values{"ticket": {"sandbox://GHOST"}}})
		if response.Code != http.StatusBadRequest {
			t.Errorf("POST /api/launch/open ticket=GHOST status = %d, want 400", response.Code)
		}
	})
}

func TestLaunchCandidates(t *testing.T) {
	t.Parallel()

	const featurePath = "/api/launch/candidates?feature=project%3Ax"
	noSeed := func(*testing.T, *storepkg.Store) {}
	type outcome struct {
		Status     int
		Pending    bool
		Refused    bool
		Empty      bool
		Candidates []string
	}
	tests := []struct {
		name, path string
		seed       func(*testing.T, *storepkg.Store)
		want       outcome
	}{
		{
			name: "pending import", path: featurePath,
			seed: func(t *testing.T, store *storepkg.Store) {
				t.Helper()
				if _, err := store.Queue(t.Context(), storepkg.VerbRequest{
					Ticket: "project:x", Verb: "import", At: testNow,
				}); err != nil {
					t.Fatalf("QueueVerbIntent(project:x, import): %v", err)
				}
			},
			want: outcome{Status: http.StatusOK, Pending: true},
		},
		{
			name: "imported feature lists its candidates", path: featurePath,
			seed: func(t *testing.T, store *storepkg.Store) {
				t.Helper()
				reconciletest.Tickets(t, store,
					storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first", Feature: "project:x"},
					storepkg.Ticket{
						URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2-second", Feature: "project:x",
						BlockedBy: []string{"sandbox://CC-1"},
					},
				)
			},
			want: outcome{Status: http.StatusOK, Candidates: []string{"sandbox://CC-1", "sandbox://CC-2"}},
		},
		{
			name: "ticket slice lists only the requested tickets",
			path: "/api/launch/candidates?ticket=sandbox%3A%2F%2FCC-2",
			seed: func(t *testing.T, store *storepkg.Store) {
				t.Helper()
				reconciletest.Tickets(t, store,
					storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first", Feature: "project:x"},
					storepkg.Ticket{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2-second", Feature: "project:y"},
				)
			},
			want: outcome{Status: http.StatusOK, Candidates: []string{"sandbox://CC-2"}},
		},
		{
			name: "refusal", path: featurePath,
			seed: func(t *testing.T, store *storepkg.Store) {
				t.Helper()
				claimed := "https://github.com/acme/alpha/issues/1"
				reconciletest.Tickets(t, store, storepkg.Ticket{URL: claimed, Repo: "alpha", Branch: "b", Feature: "project:y"})
				conflict := &storepkg.FeatureConflictError{URL: claimed, Existing: "project:y", Importing: "project:x"}
				err := store.RecordImportRefusal(
					t.Context(), "project:x", "acme/search", conflict.URL, conflict.Error(), testNow,
				)
				if err != nil {
					t.Fatalf("RecordImportRefusal(project:x): %v", err)
				}
			},
			want: outcome{Status: http.StatusOK, Refused: true},
		},
		{
			name: "candidates outrank a stale refusal", path: featurePath,
			seed: func(t *testing.T, store *storepkg.Store) {
				t.Helper()
				reconciletest.Tickets(t, store, storepkg.Ticket{
					URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first", Feature: "project:x",
				})
				conflict := &storepkg.FeatureConflictError{URL: "sandbox://CC-1", Existing: "project:y", Importing: "project:x"}
				err := store.RecordImportRefusal(
					t.Context(), "project:x", "acme/search", conflict.URL, conflict.Error(), testNow,
				)
				if err != nil {
					t.Fatalf("RecordImportRefusal(project:x): %v", err)
				}
			},
			want: outcome{Status: http.StatusOK, Candidates: []string{"sandbox://CC-1"}},
		},
		{name: "empty feature", path: featurePath, seed: noSeed, want: outcome{Status: http.StatusOK, Empty: true}},
		{
			name: "unknown ticket", path: "/api/launch/candidates?ticket=sandbox%3A%2F%2FGHOST", seed: noSeed,
			want: outcome{Status: http.StatusBadRequest},
		},
	}
	t.Run("lists each launch workflow's agent steps on today's defaults", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		reconciletest.Tickets(t, store,
			storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first", Feature: "project:x"},
		)
		server := newServer(store, testNow)
		want := []view.LaunchStep{{Step: "implement", Model: config.AgentModel, Effort: "medium"}}

		for _, path := range []string{featurePath, featurePath + "&workflow=v0"} {
			var modal view.LaunchModal
			response := do(t, server, http.MethodGet, path, req{})
			if err := json.Unmarshal([]byte(response.Body), &modal); err != nil {
				t.Fatalf("GET %s: decode: %v", path, err)
			}
			if len(modal.Launches) != 1 {
				t.Fatalf("GET %s launches = %+v, want one", path, modal.Launches)
			}
			if diff := cmp.Diff(want, modal.Launches[0].Steps); diff != "" {
				t.Errorf("GET %s steps mismatch (-want +got):\n%s", path, diff)
			}
		}
		if got := do(t, server, http.MethodGet, featurePath+"&workflow=nope", req{}); got.Code != http.StatusBadRequest {
			t.Errorf("GET with an unknown workflow status = %d, want 400", got.Code)
		}
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := openStore(t)
			tt.seed(t, store)

			response := do(t, newServer(store, testNow), http.MethodGet, tt.path, req{})
			got := outcome{Status: response.Code}
			if response.Code == http.StatusOK {
				var modal view.LaunchModal
				if err := json.Unmarshal([]byte(response.Body), &modal); err != nil {
					t.Fatalf("GET %s: decode: %v", tt.path, err)
				}
				got.Pending, got.Refused, got.Empty = modal.Pending, modal.Refused != "", modal.Empty
				for _, c := range modal.Candidates {
					got.Candidates = append(got.Candidates, c.URL)
				}
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("GET %s mismatch (-want +got):\n%s", tt.path, diff)
			}
		})
	}
}

func TestLaunchPicker(t *testing.T) {
	t.Parallel()

	response := do(t, threeFeatureServer(t), http.MethodGet, "/api/launch", req{})
	if response.Code != http.StatusOK {
		t.Fatalf("GET /api/launch status = %d, want 200", response.Code)
	}
	var picker view.LaunchPicker
	if err := json.Unmarshal([]byte(response.Body), &picker); err != nil {
		t.Fatalf("GET /api/launch: decode: %v", err)
	}
	var paths []string
	for _, f := range picker.Features {
		paths = append(paths, f.Path)
	}
	want := []string{"/f/board-scope/launch", "/f/sqlc-migration/launch"}
	if diff := cmp.Diff(want, paths); diff != "" {
		t.Errorf("GET /api/launch feature paths mismatch (-want +got):\n%s", diff)
	}
}
