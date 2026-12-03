package loop_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestRecordOpenedEvents(t *testing.T) {
	t.Parallel()
	ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "owner/cc-sandbox", Branch: "cc-1-first"}
	prObserved := derive.Observation{PRs: map[derive.BranchRef]derive.PR{
		branchRef(ticket.Repo, ticket.Branch): {Number: 41, State: derive.Open},
	}}
	type openedEvent struct{ URL, Detail string }
	tests := []struct {
		name    string
		initial derive.Observation
		want    []openedEvent
	}{
		{name: "PR appears", initial: derive.Observation{}, want: []openedEvent{{
			URL: ticket.URL, Detail: "PR #41 https://github.com/owner/cc-sandbox/pull/41",
		}}},
		{name: "PR already in previous observation", initial: prObserved},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			store := openStore(t)
			if err := store.UpsertTickets(ctx, []storepkg.Ticket{ticket}); err != nil {
				t.Fatalf("UpsertTickets: %v", err)
			}
			if err := store.SaveObservation(ctx, tt.initial); err != nil {
				t.Fatalf("SaveObservation: %v", err)
			}
			observed := tt.initial
			lp := newLoop(store, func(context.Context) (derive.Observation, error) { return observed, nil },
				fixedClock(testAt), config.Config{}, config.Workspace{}, runner.ProcessRunner{})
			for tick := range 3 {
				if tick == 1 {
					observed = prObserved
				}
				if err := lp.RunOnce(ctx); err != nil {
					t.Fatalf("RunOnce tick %d: %v", tick, err)
				}
				var got []openedEvent
				for _, event := range reconciletest.Events(t, store, "pr_opened") {
					got = append(got, openedEvent{URL: event.TicketURL, Detail: event.Detail})
				}
				var want []openedEvent
				if tick > 0 {
					want = tt.want
				}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("opened events after tick %d mismatch (-want +got):\n%s", tick, diff)
				}
			}
		})
	}
}
