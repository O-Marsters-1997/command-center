package web_test

import (
	"net/http"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestRepoRefresh(t *testing.T) {
	t.Parallel()

	t.Run("queues one intent however often it is asked", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		server := openServer(st, fixedClock(testNow), "")

		for range 2 {
			if rec := do(t, server, http.MethodPost, "/api/repos/acme/new/refresh", req{}); rec.Code != http.StatusNoContent {
				t.Errorf("POST /api/repos/acme/new/refresh = %d, want 204", rec.Code)
			}
		}

		intents, err := st.PendingIntents(t.Context(), derive.VerbRefreshRepo)
		if err != nil || len(intents) != 1 || intents[0].Ticket != "acme/new" {
			t.Errorf("pending refresh-repo intents = %+v (err %v), want exactly acme/new", intents, err)
		}
	})

	t.Run("rejects a name that is not owner/name", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		server := openServer(st, fixedClock(testNow), "")

		if rec := do(t, server, http.MethodPost, "/api/repos/acme/a%20b/refresh", req{}); rec.Code != http.StatusBadRequest {
			t.Errorf("POST with a space = %d, want 400", rec.Code)
		}
		intents, err := st.PendingIntents(t.Context(), derive.VerbRefreshRepo)
		if err != nil || len(intents) != 0 {
			t.Errorf("pending refresh-repo intents = %+v (err %v), want none", intents, err)
		}
	})
}
