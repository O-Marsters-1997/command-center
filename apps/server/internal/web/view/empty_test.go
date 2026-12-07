package view_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestReader_EmptyConsole(t *testing.T) {
	t.Parallel()

	t.Run("no project offers to add one and hides the header launch", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		reader := newReader(t, st, usage.New(cctest.Pool(st), nil), repos.New(cctest.Pool(st), nil, nil, nil, nil))

		board, err := reader.Board(t.Context(), testNow, view.Params{})
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		home, err := reader.Home(t.Context(), testNow)
		if err != nil {
			t.Fatalf("Home: %v", err)
		}
		if got := board.Empty.Unwrap().Title; got != "Add a project" || !board.LaunchInPage {
			t.Errorf("Board empty = %q, launch_in_page = %v, want Add a project, true", got, board.LaunchInPage)
		}
		if got := home.Console.Unwrap().Title; got != "Add a project" || !home.LaunchInPage {
			t.Errorf("Home console = %q, launch_in_page = %v, want Add a project, true", got, home.LaunchInPage)
		}
		launcher := board.Empty.Unwrap().Launcher.Unwrap()
		if !launcher.TrackRepo || launcher.Project != "" || launcher.Note == "" {
			t.Errorf("launcher = %+v, want a track-repo bar with no project and a note", launcher)
		}
	})

	t.Run("filters that match nothing offer a chip per filter", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		reconciletest.Tickets(t, st,
			store.Ticket{URL: "https://github.com/acme/web/issues/1", Repo: "acme/web", Branch: "cc-1", Feature: "alpha"},
		)
		reader := newReader(t, st, usage.New(cctest.Pool(st), nil), repos.New(cctest.Pool(st), nil, nil, nil, nil))

		board, err := reader.Board(t.Context(), testNow, view.Params{Filter: view.SectionBlocked})
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		want := viewkit.EmptyState{
			Kind:    viewkit.EmptyFiltered,
			Title:   "No open tickets match",
			Body:    "Nothing open matches all 1 filter. Remove one, or clear them.",
			Actions: []viewkit.EmptyAction{{Label: "Clear filters", Path: "/tickets", Key: "Esc"}},
			Keys:    []viewkit.KeyHint{},
			Chips:   []viewkit.FilterChip{{Label: "State: Blocked", Path: "/tickets"}},
			Clear:   "/tickets",
		}
		got := board.Empty.Unwrap()
		if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(viewkit.EmptyState{}, "Launcher")); diff != "" {
			t.Errorf("Board.Empty (-want +got):\n%s", diff)
		}
		if got.Launcher.IsSome() {
			t.Error("a filtered console offers a launcher, want none")
		}
		if board.LaunchInPage {
			t.Error("LaunchInPage = true, want false")
		}
	})

	t.Run("an unfiltered board with tickets has no console", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		reconciletest.Tickets(t, st,
			store.Ticket{URL: "https://github.com/acme/web/issues/1", Repo: "acme/web", Branch: "cc-1", Feature: "alpha"},
		)
		reader := newReader(t, st, usage.New(cctest.Pool(st), nil), repos.New(cctest.Pool(st), nil, nil, nil, nil))

		board, err := reader.Board(t.Context(), testNow, view.Params{})
		if err != nil {
			t.Fatalf("Board: %v", err)
		}
		if board.Empty.IsSome() {
			t.Errorf("Board.Empty = %+v, want none", board.Empty.Unwrap())
		}
	})

	t.Run("an empty factory offers to add a project", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		reader := newReader(t, st, usage.New(cctest.Pool(st), nil), repos.New(cctest.Pool(st), nil, nil, nil, nil))

		page, err := reader.Factory(t.Context(), testNow, view.FactoryParams{})
		if err != nil {
			t.Fatalf("Factory: %v", err)
		}
		if got := page.Empty.Unwrap(); got.Kind != viewkit.EmptyFirstRun || got.Title != "Add a project" {
			t.Errorf("Factory.Empty = %q %q, want a first-run Add a project", got.Kind, got.Title)
		}
	})

	t.Run("an untracked install is told to track a repo on Repos", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		reader := newReader(t, st, usage.New(cctest.Pool(st), nil), repos.New(cctest.Pool(st), nil, nil, nil, nil))

		page, err := reader.Repos(t.Context(), testNow, false, nil)
		if err != nil {
			t.Fatalf("Repos: %v", err)
		}
		if got := page.Empty.Unwrap(); got.Kind != viewkit.EmptyFirstRun || got.Title != "No repos tracked" {
			t.Errorf("Repos.Empty = %q %q, want a first-run No repos tracked", got.Kind, got.Title)
		}
	})
}
