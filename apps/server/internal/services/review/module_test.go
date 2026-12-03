package review_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
)

var now = time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC)

func fixture(t *testing.T) (*review.Module, review.Comment) {
	t.Helper()
	st := cctest.Store(t)
	reconciletest.Tickets(t, st,
		store.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1"},
		store.Ticket{URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2"},
	)
	m := review.New(cctest.Pool(st), nil)
	comment := reconcile.ReviewComment{
		Tip: "abc", Path: "a.go", Line: 3, Side: "new", Hunk: "@@ -1 +1 @@\n+x", Body: "why",
	}
	id, err := m.Add(t.Context(), "sandbox://CC-1", comment, now)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	comment.ID = id
	return m, comment
}

func TestModule_Comments(t *testing.T) {
	t.Parallel()

	t.Run("comments are scoped to their ticket", func(t *testing.T) {
		t.Parallel()
		m, comment := fixture(t)
		got, err := m.Comments(t.Context(), "sandbox://CC-1")
		if err != nil {
			t.Fatalf("Comments(CC-1): %v", err)
		}
		if diff := cmp.Diff([]review.Comment{comment}, got); diff != "" {
			t.Errorf("Comments(CC-1) mismatch (-want +got):\n%s", diff)
		}
		other, err := m.Comments(t.Context(), "sandbox://CC-2")
		if err != nil || len(other) != 0 {
			t.Errorf("Comments(CC-2) = %v, %v, want none", other, err)
		}
	})

	t.Run("an empty body is rejected", func(t *testing.T) {
		t.Parallel()
		m, comment := fixture(t)
		comment.Body = ""
		if _, err := m.Add(t.Context(), "sandbox://CC-1", comment, now); err == nil {
			t.Error("Add(empty body) = nil, want the CHECK to refuse it")
		}
	})

	t.Run("an edit rewrites the body of its own ticket's comment only", func(t *testing.T) {
		t.Parallel()
		m, comment := fixture(t)
		if err := m.Edit(t.Context(), "sandbox://CC-2", comment.ID, "hijacked"); !errors.Is(err, review.ErrNotFound) {
			t.Errorf("Edit(other ticket) = %v, want ErrNotFound", err)
		}
		if err := m.Edit(t.Context(), "sandbox://CC-1", comment.ID, ""); err == nil {
			t.Error("Edit(empty body) = nil, want the CHECK to refuse it")
		}
		if err := m.Edit(t.Context(), "sandbox://CC-1", comment.ID, "better"); err != nil {
			t.Fatalf("Edit: %v", err)
		}
		got, err := m.Comments(t.Context(), "sandbox://CC-1")
		if err != nil || len(got) != 1 || got[0].Body != "better" {
			t.Errorf("Comments after edit = %v, %v, want one reading %q", got, err, "better")
		}
	})

	t.Run("delete only reaches the named ticket", func(t *testing.T) {
		t.Parallel()
		m, comment := fixture(t)
		if err := m.Delete(t.Context(), "sandbox://CC-2", comment.ID); !errors.Is(err, review.ErrNotFound) {
			t.Errorf("Delete(other ticket) = %v, want ErrNotFound", err)
		}
		if got, err := m.Comments(t.Context(), "sandbox://CC-1"); err != nil || len(got) != 1 {
			t.Fatalf("comments after refused delete = %d, %v, want 1", len(got), err)
		}
		if err := m.Delete(t.Context(), "sandbox://CC-1", comment.ID); err != nil {
			t.Fatalf("Delete(CC-1): %v", err)
		}
		if got, err := m.Comments(t.Context(), "sandbox://CC-1"); err != nil || len(got) != 0 {
			t.Errorf("comments after delete = %d, %v, want 0", len(got), err)
		}
	})

	t.Run("clearing a ticket leaves no comments and spares other tickets", func(t *testing.T) {
		t.Parallel()
		m, comment := fixture(t)
		if _, err := m.Add(t.Context(), "sandbox://CC-2", comment, now); err != nil {
			t.Fatalf("Add(CC-2): %v", err)
		}
		if err := m.ClearTicket(t.Context(), "sandbox://CC-1"); err != nil {
			t.Fatalf("ClearTicket(CC-1): %v", err)
		}
		if got, err := m.Comments(t.Context(), "sandbox://CC-1"); err != nil || len(got) != 0 {
			t.Errorf("CC-1 comments after clear = %d, %v, want 0", len(got), err)
		}
		if got, err := m.Comments(t.Context(), "sandbox://CC-2"); err != nil || len(got) != 1 {
			t.Errorf("CC-2 comments after clear = %d, %v, want 1", len(got), err)
		}
	})
}
