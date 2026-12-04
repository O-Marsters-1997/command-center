package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestServer_logPageIsShell(t *testing.T) {
	t.Parallel()

	target := "/ticket/" + url.PathEscape("https://github.com/o/r/issues/77") + "/log"
	rec := do(t, newServer(openStore(t), testNow), http.MethodGet, target, req{})
	if got := rec.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want the shell's text/html", got)
	}
}

func shellStore(t *testing.T, observedAt *time.Time, tickErr string) *storepkg.Store {
	t.Helper()

	ctx := t.Context()
	store := openStore(t)
	ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first"}
	if err := store.UpsertTickets(ctx, []storepkg.Ticket{ticket}); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	if observedAt != nil {
		obs := derive.Observation{ObservedAt: *observedAt, PRs: map[derive.BranchRef]derive.PR{}}
		if err := store.SaveObservation(ctx, obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}
	}
	if tickErr != "" {
		if observedAt == nil {
			t.Fatal("a tick error is recorded against the observation's own instant, so it needs one")
		}
		tickError := storepkg.TickError{At: observedAt.Add(time.Second), Message: tickErr}
		if err := store.RecordTickError(ctx, tickError.At, tickError.Message); err != nil {
			t.Fatalf("RecordTickError: %v", err)
		}
	}
	return store
}
