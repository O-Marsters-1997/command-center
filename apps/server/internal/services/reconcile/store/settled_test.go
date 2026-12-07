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
	skeleton := storepkg.RunSkeleton{Ticket: ticket, Kind: "agent", PromptHash: "h"}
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
