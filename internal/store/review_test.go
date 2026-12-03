package store_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/internal/plan"
	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/store/cctest"
	"github.com/O-Marsters-1997/command-center/internal/store/storetest"
)

func reviewFixture(t *testing.T) (*storepkg.Store, func(ticket string) int) {
	t.Helper()
	st := openStore(t)
	storetest.Tickets(t, st,
		storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1"},
		storepkg.Ticket{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2"},
	)
	pool := cctest.Pool(st)
	for _, ticket := range []string{"sandbox://CC-1", "sandbox://CC-2"} {
		_, err := pool.Exec(t.Context(),
			`INSERT INTO review_comments (ticket_id, tip, path, line, side, hunk, body, created_at)
			 VALUES ($1, 'abc', 'a.go', 3, 'new', '@@', 'why', $2)`, ticket, testNow)
		if err != nil {
			t.Fatalf("seed comment on %s: %v", ticket, err)
		}
	}
	count := func(ticket string) int {
		var n int
		err := pool.QueryRow(t.Context(), `SELECT count(*) FROM review_comments WHERE ticket_id = $1`, ticket).Scan(&n)
		if err != nil {
			t.Fatalf("count comments on %s: %v", ticket, err)
		}
		return n
	}
	return st, count
}

func TestStore_ClearsReviewComments(t *testing.T) {
	t.Parallel()

	t.Run("request changes clears one ticket and queues one follow-up", func(t *testing.T) {
		t.Parallel()
		st, count := reviewFixture(t)
		payload := storepkg.FollowUpPayload{Message: "fix it"}
		if err := st.RequestChanges(t.Context(), "sandbox://CC-1", payload, testNow); err != nil {
			t.Fatalf("RequestChanges(CC-1): %v", err)
		}
		if got := count("sandbox://CC-1"); got != 0 {
			t.Errorf("CC-1 comments after request = %d, want 0", got)
		}
		if got := count("sandbox://CC-2"); got != 1 {
			t.Errorf("CC-2 comments after request = %d, want 1", got)
		}
		intents, err := st.PendingVerbIntents(t.Context(), plan.VerbFollowUp)
		if err != nil || len(intents) != 1 || storepkg.DecodeFollowUpPayload(intents[0].Payload).Message != "fix it" {
			t.Errorf("PendingVerbIntents(follow-up) = %v, %v, want one carrying the message", intents, err)
		}
	})

	t.Run("raise clears one ticket and queues one raise", func(t *testing.T) {
		t.Parallel()
		st, count := reviewFixture(t)
		if _, err := st.Raise(t.Context(), "sandbox://CC-1", "abc", testNow); err != nil {
			t.Fatalf("Raise(CC-1): %v", err)
		}
		if got := count("sandbox://CC-1"); got != 0 {
			t.Errorf("CC-1 comments after raise = %d, want 0", got)
		}
		if got := count("sandbox://CC-2"); got != 1 {
			t.Errorf("CC-2 comments after raise = %d, want 1", got)
		}
		intents, err := st.PendingVerbIntents(t.Context(), plan.VerbRaise)
		if err != nil || len(intents) != 1 {
			t.Errorf("PendingVerbIntents(raise) = %v, %v, want one", intents, err)
		}
	})
}
