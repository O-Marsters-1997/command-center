package store_test

import (
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
)

func TestStore_LastVisit(t *testing.T) {
	t.Parallel()
	store := openStoreAt(t, cctest.DSN(t))

	got, err := store.LastVisit(t.Context())
	if err != nil || got.IsSome() {
		t.Fatalf("LastVisit before any visit = %v, %v, want none", got, err)
	}

	first := time.Date(2026, 12, 4, 17, 40, 0, 0, time.UTC)
	second := first.Add(48 * time.Hour)
	for _, at := range []time.Time{first, second} {
		if err := store.MarkVisit(t.Context(), at); err != nil {
			t.Fatalf("MarkVisit(%v): %v", at, err)
		}
	}
	got, err = store.LastVisit(t.Context())
	if err != nil {
		t.Fatalf("LastVisit: %v", err)
	}
	if at, ok := got.Get(); !ok || !at.Equal(second) {
		t.Errorf("LastVisit after two marks = %v, want %v", got, second)
	}
}
