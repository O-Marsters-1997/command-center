package view_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

const (
	openURL   = "https://github.com/acme/web/issues/1"
	mergedURL = "https://github.com/acme/web/issues/2"
	closedURL = "https://github.com/acme/web/issues/3"
)

func settledReader(t *testing.T, withOpen bool) *view.Reader {
	t.Helper()
	st, reposModule := settledStore(t, withOpen)
	return newReader(t, st, usage.New(cctest.Pool(st), nil), reposModule)
}

func settledStore(t *testing.T, withOpen bool) (*store.Store, *repos.Module) {
	t.Helper()
	st := cctest.Store(t)
	tickets := []store.Ticket{
		{URL: mergedURL, Repo: "acme/web", Branch: "cc-2", Title: "Merged one", Feature: "alpha"},
		{URL: closedURL, Repo: "acme/web", Branch: "cc-3", Title: "Closed one", Feature: "beta"},
	}
	if withOpen {
		open := store.Ticket{URL: openURL, Repo: "acme/web", Branch: "cc-1", Title: "Open one", Feature: "alpha"}
		tickets = append(tickets, open)
	}
	reconciletest.Tickets(t, st, tickets...)
	merged := store.Settlement{
		Outcome: store.SettledMerged, LaunchToMerge: option.Some(100 * time.Minute),
		PushesToGreen: option.Some(2), Runs: 1, CostUSD: 1.5,
	}
	if err := st.Withdraw(t.Context(), derive.TicketURL(mergedURL), testNow.Add(-2*time.Hour), merged); err != nil {
		t.Fatalf("Withdraw merged: %v", err)
	}
	closed := store.Settlement{Outcome: store.SettledClosed, CostUSD: 0.5}
	if err := st.Withdraw(t.Context(), derive.TicketURL(closedURL), testNow.Add(-time.Hour), closed); err != nil {
		t.Fatalf("Withdraw closed: %v", err)
	}
	reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	if err := reposModule.UpsertRepo(t.Context(), repos.Repo{
		Name: "acme/web", Phase: derive.RepoReady, TrackedAt: testNow,
	}); err != nil {
		t.Fatalf("UpsertRepo: %v", err)
	}
	return st, reposModule
}

func TestReader_DoneTab(t *testing.T) {
	t.Parallel()

	t.Run("lists settled tickets newest first under a summary", func(t *testing.T) {
		t.Parallel()
		board, err := settledReader(t, true).Board(t.Context(), testNow, view.Params{Filter: view.SectionDone})
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		tab := board.Done.Unwrap()
		var got [][3]string
		for _, row := range tab.Rows {
			got = append(got, [3]string{row.Ref, row.Outcome, row.Facts})
		}
		want := [][3]string{
			{"#3", "Closed, not merged", "PR closed without merging · worktree freed"},
			{"#2", "Merged", "1h 40m launch to merge · 2 pushes to green · 1 run"},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Done rows (ref, outcome, facts) (-want +got):\n%s", diff)
		}
		wantSummary := "1 merged · 1 closed without merging · $1.50 (calibrating) · median 1h 40m launch to merge"
		if tab.Summary != wantSummary {
			t.Errorf("Done summary = %q, want %q", tab.Summary, wantSummary)
		}
		if board.Done.IsSome() && board.Empty.IsSome() {
			t.Errorf("Board.Empty = %+v with rows listed, want none", board.Empty.Unwrap())
		}
	})

	t.Run("a search that matches nothing offers to clear it", func(t *testing.T) {
		t.Parallel()
		params := view.Params{Filter: view.SectionDone, Q: "zzz", Range: view.DoneRangeAll}
		board, err := settledReader(t, true).Board(t.Context(), testNow, params)
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		empty := board.Empty.Unwrap()
		if empty.Kind != viewkit.EmptyFiltered || empty.Title != "No done tickets match" || len(empty.Chips) != 1 {
			t.Errorf("Board.Empty = %+v, want a filtered console with one chip", empty)
		}
	})

	t.Run("a feature settled out of the open board stays selectable", func(t *testing.T) {
		t.Parallel()
		params := view.Params{Filter: view.SectionDone, Feature: "beta"}
		board, err := settledReader(t, true).Board(t.Context(), testNow, params)
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		if got := len(board.Done.Unwrap().Rows); got != 1 {
			t.Errorf("Done rows for feature beta = %d, want 1", got)
		}
	})
}

func TestReader_OpenTabsPointToDone(t *testing.T) {
	t.Parallel()

	t.Run("All open ends in a link to the done tab", func(t *testing.T) {
		t.Parallel()
		board, err := settledReader(t, true).Board(t.Context(), testNow, view.Params{})
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		want := view.DoneLink{
			Title: "2 done tickets", Meta: "Last settled 1h ago · Closed one", Path: "/tickets?filter=done",
		}
		if diff := cmp.Diff(want, board.DoneLink.Unwrap()); diff != "" {
			t.Errorf("Board.DoneLink (-want +got):\n%s", diff)
		}
		if board.Done.IsSome() {
			t.Error("Board.Done is set on the open tab, want none")
		}
	})

	t.Run("no open tickets shows the caught-up console", func(t *testing.T) {
		t.Parallel()
		board, err := settledReader(t, false).Board(t.Context(), testNow, view.Params{})
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		empty := board.Empty.Unwrap()
		if empty.Kind != viewkit.EmptyCaughtUp || empty.Title != "No open tickets" || !board.LaunchInPage {
			t.Errorf("Board.Empty = %+v, launch_in_page = %v, want caught-up, true", empty, board.LaunchInPage)
		}
		if board.DoneLink.IsSome() {
			t.Error("Board.DoneLink is set beside the caught-up console, want none")
		}
	})
}
