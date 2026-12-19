package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

const settledURL = "sandbox://CC-1"

func sameOption[T comparable](a, b option.Option[T]) bool {
	return a.IsSome() == b.IsSome() && (a.IsNone() || a.Unwrap() == b.Unwrap())
}

var optionOpts = cmp.Options{
	cmp.Comparer(sameOption[int]),
	cmp.Comparer(sameOption[time.Duration]),
}

var closedSettlement = storepkg.Settlement{Outcome: storepkg.SettledClosed}

func seedSettledTicket(t *testing.T, store *storepkg.Store) {
	t.Helper()
	ticket := storepkg.Ticket{URL: settledURL, Repo: "repo", Branch: "cc-1"}
	if err := store.UpsertTickets(t.Context(), []storepkg.Ticket{ticket}); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
}

func seedRunFor(t *testing.T, store *storepkg.Store, ticket string) derive.RunID {
	t.Helper()
	skeleton := storepkg.RunSkeleton{Ticket: ticket, Kind: "agent", PromptHash: "h", Workflow: defaultRef}
	id, _, err := store.InsertSessionRunSkeleton(t.Context(), skeleton)
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	return id
}

func TestStore_SettledTicket(t *testing.T) {
	t.Parallel()
	settledAt := testNow.Add(time.Hour)

	t.Run("a merged settlement reads back whole", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		ticket := storepkg.Ticket{URL: settledURL, Repo: "repo", Branch: "cc-1", Title: "One", Feature: "f"}
		if err := store.UpsertTickets(t.Context(), []storepkg.Ticket{ticket}); err != nil {
			t.Fatalf("UpsertTickets: %v", err)
		}
		want := storepkg.Settlement{
			Outcome: storepkg.SettledMerged, PRNumber: option.Some(42), LaunchToMerge: option.Some(90 * time.Minute),
			PushesToGreen: option.Some(2), Runs: 3, CostUSD: 1.25,
		}
		if err := store.Withdraw(t.Context(), settledURL, settledAt, want); err != nil {
			t.Fatalf("Withdraw: %v", err)
		}
		got, err := store.SettledTicket(t.Context(), settledURL)
		if err != nil {
			t.Fatalf("SettledTicket: %v", err)
		}
		if diff := cmp.Diff(want, got.Settlement, optionOpts); diff != "" {
			t.Errorf("SettledTicket().Settlement mismatch (-want +got):\n%s", diff)
		}
		if got.Title != "One" || !got.SettledAt.Equal(settledAt) || got.LogsExpired {
			t.Errorf("SettledTicket() = %+v, want title One, settled at %v, logs kept", got, settledAt)
		}
	})

	t.Run("a closed settlement keeps absent figures absent", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		seedSettledTicket(t, store)
		want := closedSettlement
		if err := store.Withdraw(t.Context(), settledURL, settledAt, want); err != nil {
			t.Fatalf("Withdraw: %v", err)
		}
		got, err := store.SettledTicket(t.Context(), settledURL)
		if err != nil {
			t.Fatalf("SettledTicket: %v", err)
		}
		if diff := cmp.Diff(want, got.Settlement, optionOpts); diff != "" {
			t.Errorf("SettledTicket().Settlement mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("an unsettled ticket is not found", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		seedSettledTicket(t, store)
		if _, err := store.SettledTicket(t.Context(), settledURL); !errors.Is(err, storepkg.ErrNotFound) {
			t.Errorf("SettledTicket(unsettled) error = %v, want ErrNotFound", err)
		}
	})

	t.Run("re-importing clears the settled row", func(t *testing.T) {
		t.Parallel()
		store := openStore(t)
		imported := []storepkg.ImportedTicket{{URL: settledURL, Repo: "repo", Branch: "cc-1", Title: "One"}}
		if err := store.ImportTickets(t.Context(), "f", "", imported, testNow); err != nil {
			t.Fatalf("ImportTickets: %v", err)
		}
		if err := store.Withdraw(t.Context(), settledURL, settledAt, closedSettlement); err != nil {
			t.Fatalf("Withdraw: %v", err)
		}
		if err := store.ImportTickets(t.Context(), "f", "", imported, settledAt.Add(time.Hour)); err != nil {
			t.Fatalf("ImportTickets again: %v", err)
		}
		if _, err := store.SettledTicket(t.Context(), settledURL); !errors.Is(err, storepkg.ErrNotFound) {
			t.Errorf("SettledTicket after re-import error = %v, want ErrNotFound", err)
		}
	})
}

func TestStore_ClaimExpiredRunLogs(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	seedSettledTicket(t, store)
	run := seedRunFor(t, store, settledURL)
	merged := storepkg.Settlement{Outcome: storepkg.SettledMerged, Runs: 1}
	if err := store.Withdraw(t.Context(), settledURL, testNow, merged); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}

	got, err := store.ClaimExpiredRunLogs(t.Context(), testNow.Add(storepkg.RunLogRetention-time.Hour))
	if err != nil {
		t.Fatalf("ClaimExpiredRunLogs before retention: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("ClaimExpiredRunLogs before retention = %v, want none", got)
	}

	got, err = store.ClaimExpiredRunLogs(t.Context(), testNow.Add(storepkg.RunLogRetention+time.Hour))
	if err != nil {
		t.Fatalf("ClaimExpiredRunLogs after retention: %v", err)
	}
	if diff := cmp.Diff([]derive.RunID{run}, got); diff != "" {
		t.Errorf("ClaimExpiredRunLogs after retention mismatch (-want +got):\n%s", diff)
	}
	settled, err := store.SettledTicket(t.Context(), settledURL)
	if err != nil {
		t.Fatalf("SettledTicket: %v", err)
	}
	if !settled.LogsExpired {
		t.Error("SettledTicket().LogsExpired = false after the claim, want true")
	}

	got, err = store.ClaimExpiredRunLogs(t.Context(), testNow.Add(storepkg.RunLogRetention+2*time.Hour))
	if err != nil {
		t.Fatalf("ClaimExpiredRunLogs again: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("second ClaimExpiredRunLogs = %v, want none", got)
	}
}

func TestStore_SettledTickets(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	tickets := []storepkg.Ticket{
		{URL: "sandbox://CC-1", Repo: "a", Branch: "b1", Title: "Add the ledger", Feature: "ledger"},
		{URL: "sandbox://CC-2", Repo: "a", Branch: "b2", Title: "Fix paging", Feature: "ledger"},
		{URL: "sandbox://CC-3", Repo: "b", Branch: "b3", Title: "Rotate keys", Feature: "keys"},
	}
	if err := store.UpsertTickets(t.Context(), tickets); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	settle := func(url string, at time.Time, s storepkg.Settlement) {
		t.Helper()
		if err := store.Withdraw(t.Context(), derive.TicketURL(url), at, s); err != nil {
			t.Fatalf("Withdraw(%s): %v", url, err)
		}
	}
	settle("sandbox://CC-1", testNow, storepkg.Settlement{
		Outcome: storepkg.SettledMerged, LaunchToMerge: option.Some(time.Hour), CostUSD: 1.5,
	})
	settle("sandbox://CC-2", testNow.Add(time.Hour), storepkg.Settlement{
		Outcome: storepkg.SettledMerged, LaunchToMerge: option.Some(3 * time.Hour), CostUSD: 2,
	})
	settle("sandbox://CC-3", testNow.Add(2*time.Hour), storepkg.Settlement{Outcome: storepkg.SettledClosed, CostUSD: 0.5})

	tests := []struct {
		name       string
		query      storepkg.SettledQuery
		wantURLs   []string
		wantTotal  int
		wantMerged int
		wantCost   float64
		wantMedian option.Option[time.Duration]
	}{
		{
			name:      "newest first with the summary over every match, costing only merges",
			query:     storepkg.SettledQuery{Limit: 50},
			wantURLs:  []string{"sandbox://CC-3", "sandbox://CC-2", "sandbox://CC-1"},
			wantTotal: 3, wantMerged: 2, wantCost: 3.5, wantMedian: option.Some(2 * time.Hour),
		},
		{
			name:      "paging keeps the totals",
			query:     storepkg.SettledQuery{Limit: 1, Offset: 1},
			wantURLs:  []string{"sandbox://CC-2"},
			wantTotal: 3, wantMerged: 2, wantCost: 3.5, wantMedian: option.Some(2 * time.Hour),
		},
		{
			name:      "repo and feature narrow together",
			query:     storepkg.SettledQuery{Repos: []string{"a"}, Feature: "ledger", Limit: 50},
			wantURLs:  []string{"sandbox://CC-2", "sandbox://CC-1"},
			wantTotal: 2, wantMerged: 2, wantCost: 3.5, wantMedian: option.Some(2 * time.Hour),
		},
		{
			name:      "since drops older settlements",
			query:     storepkg.SettledQuery{Since: option.Some(testNow.Add(30 * time.Minute)), Limit: 50},
			wantURLs:  []string{"sandbox://CC-3", "sandbox://CC-2"},
			wantTotal: 2, wantMerged: 1, wantCost: 2, wantMedian: option.Some(3 * time.Hour),
		},
		{
			name:      "search matches title case-insensitively; a closed ticket costs nothing",
			query:     storepkg.SettledQuery{Search: "KEYS", Limit: 50},
			wantURLs:  []string{"sandbox://CC-3"},
			wantTotal: 1, wantCost: 0, wantMedian: option.None[time.Duration](),
		},
		{
			name:       "no match leaves an empty summary",
			query:      storepkg.SettledQuery{Search: "nothing", Limit: 50},
			wantURLs:   []string{},
			wantMedian: option.None[time.Duration](),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := store.SettledTickets(t.Context(), tt.query)
			if err != nil {
				t.Fatalf("SettledTickets(%+v): %v", tt.query, err)
			}
			urls := make([]string, len(got.Tickets))
			for i, s := range got.Tickets {
				urls[i] = s.URL
			}
			if diff := cmp.Diff(tt.wantURLs, urls); diff != "" {
				t.Errorf("SettledTickets(%+v) urls mismatch (-want +got):\n%s", tt.query, diff)
			}
			if got.Total != tt.wantTotal || got.Merged != tt.wantMerged || got.Closed != tt.wantTotal-tt.wantMerged ||
				got.CostUSD != tt.wantCost || !sameOption(got.MedianLaunchToMerge, tt.wantMedian) {
				t.Errorf("SettledTickets(%+v) summary = %+v, want total %d merged %d cost %v median %v",
					tt.query, got, tt.wantTotal, tt.wantMerged, tt.wantCost, tt.wantMedian)
			}
		})
	}

	t.Run("features list each settled feature once within the repos", func(t *testing.T) {
		t.Parallel()
		all, err := store.SettledFeatures(t.Context(), nil)
		if err != nil {
			t.Fatalf("SettledFeatures: %v", err)
		}
		if diff := cmp.Diff([]string{"keys", "ledger"}, all); diff != "" {
			t.Errorf("SettledFeatures(nil) mismatch (-want +got):\n%s", diff)
		}
		inA, err := store.SettledFeatures(t.Context(), []string{"a"})
		if err != nil {
			t.Fatalf("SettledFeatures(a): %v", err)
		}
		if diff := cmp.Diff([]string{"ledger"}, inA); diff != "" {
			t.Errorf("SettledFeatures(a) mismatch (-want +got):\n%s", diff)
		}
	})
}
