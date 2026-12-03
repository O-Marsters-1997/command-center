package store_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestStore_RefreshFacts(t *testing.T) {
	t.Parallel()
	st := openStore(t)
	ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1"}
	reconciletest.Tickets(t, st, ticket)
	appendEvents(t, st,
		storepkg.Event{At: testNow, Kind: storepkg.EventRefreshRefused, Detail: "no ticket"},
		storepkg.Event{At: testNow, TicketURL: ticket.URL, Kind: storepkg.EventRefreshRefused, Detail: "conflict"},
	)

	facts, err := st.RefreshFacts(t.Context())
	if err != nil {
		t.Fatalf("RefreshFacts: %v", err)
	}
	if _, ok := facts[""]; ok {
		t.Errorf("RefreshFacts() = %+v, want no ticketless entry", facts)
	}
	if got := facts[derive.TicketURL(ticket.URL)]; !got.Refused || got.Reason != "conflict" {
		t.Errorf("RefreshFacts()[CC-1] = %+v, want refused with reason %q", got, "conflict")
	}

	appendEvents(t, st, storepkg.Event{
		At: testNow, TicketURL: ticket.URL, Kind: storepkg.EventMergeAborted, Detail: "c1 b1 aborted",
	})
	facts, err = st.RefreshFacts(t.Context())
	if err != nil {
		t.Fatalf("RefreshFacts after abort: %v", err)
	}
	held, ok := facts[derive.TicketURL(ticket.URL)].Held.Get()
	if want := (derive.ConflictAt{BranchTip: "c1", BaseTip: "b1"}); !ok || held != want {
		t.Errorf("RefreshFacts()[CC-1].Held = %+v, %v, want %+v", held, ok, want)
	}
}
