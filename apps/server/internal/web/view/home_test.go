package view_test

import (
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

func TestReader_HomeRecap(t *testing.T) {
	t.Parallel()

	t.Run("busy Home folds what settled in the last 7 days when there is no last visit", func(t *testing.T) {
		t.Parallel()
		home, err := settledReader(t, true).Home(t.Context(), testNow)
		if err != nil {
			t.Fatalf("Home: %v", err)
		}
		recap := home.Recap.Unwrap()
		if want := "2 tickets settled since you were last here"; recap.Title != want {
			t.Errorf("Recap.Title = %q, want %q", recap.Title, want)
		}
		if want := testNow.AddDate(0, 0, -7).Format("Mon 15:04"); recap.Since != want {
			t.Errorf("Recap.Since = %q, want %q", recap.Since, want)
		}
		if want := "1 merged, 1 closed · $1.50 (calibrating) · since " + recap.Since; recap.Meta != want {
			t.Errorf("Recap.Meta = %q, want %q", recap.Meta, want)
		}
		if len(recap.Rows) != 2 || recap.DoneLine != "See all 2 done tickets" || recap.DonePath != "/tickets?filter=done" {
			t.Errorf("Recap = %+v, want 2 rows linking to the 2 done tickets", recap)
		}
		if home.Console.IsSome() {
			t.Errorf("Home.Console = %+v with open work, want none", home.Console.Unwrap())
		}
	})

	t.Run("the recap starts from the last visit", func(t *testing.T) {
		t.Parallel()
		st, reposModule := settledStore(t, true)
		if err := st.MarkVisit(t.Context(), testNow.Add(-90*time.Minute)); err != nil {
			t.Fatalf("MarkVisit: %v", err)
		}
		home, err := newReader(t, st, usage.New(cctest.Pool(st), nil), reposModule).Home(t.Context(), testNow)
		if err != nil {
			t.Fatalf("Home: %v", err)
		}
		recap := home.Recap.Unwrap()
		if len(recap.Rows) != 1 || recap.Rows[0].Ref != "#3" || recap.Title != "1 ticket settled since you were last here" {
			t.Errorf("Recap = %+v, want only #3 settled since the visit", recap)
		}
	})

	t.Run("caught-up Home leads with the console, then the ledger", func(t *testing.T) {
		t.Parallel()
		home, err := settledReader(t, false).Home(t.Context(), testNow)
		if err != nil {
			t.Fatalf("Home: %v", err)
		}
		console := home.Console.Unwrap()
		if console.Kind != viewkit.EmptyCaughtUp || console.Title != "All caught up" || !console.Compact {
			t.Errorf("Home.Console = %+v, want a compact caught-up console", console)
		}
		since := testNow.AddDate(0, 0, -7).Format("Mon 15:04")
		if want := "All caught up · 2 tickets settled since " + since; home.Sub != want {
			t.Errorf("Home.Sub = %q, want %q", home.Sub, want)
		}
		if got := home.Recap.Unwrap().Title; got != "Since you were last here" {
			t.Errorf("Recap.Title = %q, want the section heading", got)
		}
	})

	t.Run("nothing settled means no recap", func(t *testing.T) {
		t.Parallel()
		st, reposModule := settledStore(t, true)
		if err := st.MarkVisit(t.Context(), testNow); err != nil {
			t.Fatalf("MarkVisit: %v", err)
		}
		home, err := newReader(t, st, usage.New(cctest.Pool(st), nil), reposModule).Home(t.Context(), testNow)
		if err != nil {
			t.Fatalf("Home: %v", err)
		}
		if home.Recap.IsSome() {
			t.Errorf("Home.Recap = %+v, want none", home.Recap.Unwrap())
		}
	})
}

func TestReader_HomeMerged(t *testing.T) {
	t.Parallel()

	home, err := settledReader(t, true).Home(t.Context(), testNow)
	if err != nil {
		t.Fatalf("Home: %v", err)
	}
	if len(home.Merged) != 1 || home.Merged[0].Title != "Merged one" || !strings.HasSuffix(home.Merged[0].Meta, "2h ago") {
		t.Errorf("Home.Merged = %+v, want only the merged ticket, settled 2h ago", home.Merged)
	}
	if want := "1 merged · $0.00 (calibrating) per merge"; home.Usage.Spent.Sub != want {
		t.Errorf("Usage.Spent.Sub = %q, want %q", home.Usage.Spent.Sub, want)
	}
}
