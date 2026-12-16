package web_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func imported(t tracker.Ticket, repo string) storepkg.ImportedTicket {
	return storepkg.ImportedTicket{
		URL: t.URL, Title: t.Title, Body: t.Body, Status: t.Status, BlockedBy: t.BlockedBy,
		Branch: tracker.BranchSlug(t.Number, t.Title), Repo: repo,
	}
}

func TestFeatures(t *testing.T) {
	t.Parallel()

	t.Run("handle features shows the last refusal", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		store := openStore(t)
		ticketURL := "https://github.com/acme/alpha/issues/1"
		seed := []storepkg.ImportedTicket{imported(tracker.Ticket{URL: ticketURL, Number: 1, Title: "Add x"}, "alpha")}
		if err := store.ImportFeatureTickets(ctx, "project:x", seed, testNow); err != nil {
			t.Fatalf("seed ImportTickets: %v", err)
		}

		conflict := &storepkg.FeatureConflictError{URL: ticketURL, Existing: "project:x", Importing: "project:y"}
		err := store.RecordImportRefusal(ctx, "project:y", "acme/search", conflict.URL, conflict.Error(), testNow)
		if err != nil {
			t.Fatalf("RecordImportRefusal(project:y): %v", err)
		}

		page := apiRepos(t, newServer(store, testNow))
		refusal, ok := page.LastImportError.Get()
		if !ok {
			t.Fatal("GET /api/repos has no last import error")
		}
		if refusal.Feature != "project:y" || !strings.Contains(refusal.Message, ticketURL) ||
			!strings.Contains(refusal.Message, "already belongs to feature") {
			t.Errorf("import refusal = %+v, want feature project:y naming %s and the owning feature", refusal, ticketURL)
		}
	})

	t.Run("handle import feature queues import and nudges the loop", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		store := openStore(t)
		var nudged atomic.Bool
		server := openNudgingServer(store, func() { nudged.Store(true) })
		result := do(t, server, http.MethodPost, "/api/features/"+url.PathEscape("project:x")+"/import", req{})
		if result.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want 303", result.Code)
		}
		if !nudged.Load() {
			t.Error("handleImportFeature did not nudge the loop")
		}

		pending, err := store.PendingIntents(ctx, "import")
		if err != nil {
			t.Fatalf("PendingVerbIntents(import): %v", err)
		}
		if len(pending) != 1 || pending[0].Ticket != "project:x" {
			t.Fatalf("pending import intents = %+v, want one queued for project:x", pending)
		}
	})

	t.Run("handle import feature answers the queued intent to a JSON client", func(t *testing.T) {
		t.Parallel()

		store := openStore(t)
		result := do(t, newServer(store, testNow), http.MethodPost, "/api/features/"+url.PathEscape("project:x")+"/import",
			req{Header: http.Header{"Accept": {"application/json"}}})
		pending, err := store.PendingIntents(t.Context(), "import")
		if err != nil || len(pending) != 1 {
			t.Fatalf("pending import intents = %+v, %v, want one", pending, err)
		}
		want := fmt.Sprintf(`"intent":%d`, pending[0].ID)
		if result.Code != http.StatusOK || !strings.Contains(result.Body, want) {
			t.Errorf("POST import = %d %q, want 200 containing %s", result.Code, result.Body, want)
		}
	})

	t.Run("handle import feature carries the repo and returns to projects", func(t *testing.T) {
		t.Parallel()

		store := openStore(t)
		form := url.Values{"repo": {"acme/alpha"}, "return": {"/repos"}}
		result := do(t, newServer(store, testNow), http.MethodPost, "/api/features/"+url.PathEscape("project:x")+"/import",
			req{Form: form})
		if result.Code != http.StatusSeeOther || result.Location != "/repos" {
			t.Errorf("POST import = %d %q, want 303 to /repos", result.Code, result.Location)
		}
		pending, err := store.PendingIntents(t.Context(), "import")
		if err != nil {
			t.Fatalf("PendingVerbIntents(import): %v", err)
		}
		if len(pending) != 1 || pending[0].Payload != "acme/alpha" {
			t.Errorf("pending import intents = %+v, want one scoped to acme/alpha", pending)
		}
		malformed := req{Form: url.Values{"repo": {"nope"}}}
		bad := do(t, newServer(store, testNow), http.MethodPost, "/api/features/x/import", malformed)
		if bad.Code != http.StatusBadRequest {
			t.Errorf("POST import with a malformed repo = %d, want 400", bad.Code)
		}
	})

	t.Run("handle import feature redirects home", func(t *testing.T) {
		t.Parallel()

		result := do(t, newServer(openStore(t), testNow), http.MethodPost,
			"/api/features/"+url.PathEscape("project:x")+"/import", req{})
		if result.Code != http.StatusSeeOther || result.Location != "/" {
			t.Errorf("POST import = %d %q, want 303 to /", result.Code, result.Location)
		}
	})
}
