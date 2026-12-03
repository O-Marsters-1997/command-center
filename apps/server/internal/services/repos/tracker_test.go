package repos_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker/trackertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

func readyModule(t *testing.T, resolve tracker.Resolver, remotes map[string]string) *repos.Module {
	t.Helper()
	m := repos.New(cctest.Pool(cctest.Store(t)), resolve, nil, nil, nil)
	at := time.Date(2026, 10, 8, 9, 0, 0, 0, time.UTC)
	for name, remote := range remotes {
		tracked := repos.Repo{Name: name, Remote: remote, Phase: repo.Ready, TrackedAt: at}
		if err := m.UpsertRepo(t.Context(), tracked); err != nil {
			t.Fatalf("UpsertRepo(%s): %v", name, err)
		}
	}
	return m
}

func TestModule_FeatureTickets(t *testing.T) {
	t.Parallel()
	issue := func(url string, n int) tracker.Ticket {
		return tracker.Ticket{URL: url, Number: n, Title: "Add x", Status: "ready"}
	}
	resolve := trackertest.ByRemote(map[string]tracker.Source{
		"github.com/acme/alpha": &trackertest.Source{ByFeature: map[string][]tracker.Ticket{"project:x": {issue("a1", 1)}}},
		"github.com/acme/beta":  &trackertest.Source{ByFeature: map[string][]tracker.Ticket{"project:x": {issue("b2", 2)}}},
	})
	remotes := map[string]string{"alpha": "git@github.com:acme/alpha.git", "beta": "git@github.com:acme/beta.git"}

	t.Run("reads every ready repo and computes each branch", func(t *testing.T) {
		t.Parallel()
		m := readyModule(t, resolve, remotes)
		got, err := m.FeatureTickets(t.Context(), "project:x", "", nil)
		if err != nil {
			t.Fatalf("FeatureTickets: %v", err)
		}
		kind := config.DefaultRepoSettings().Tracker
		want := map[string]reconcile.ImportedTicket{
			"a1": {
				URL: "a1", Title: "Add x", Status: "ready", Branch: tracker.BranchSlug(1, "Add x"),
				Repo: "alpha", Source: kind,
			},
			"b2": {
				URL: "b2", Title: "Add x", Status: "ready", Branch: tracker.BranchSlug(2, "Add x"),
				Repo: "beta", Source: kind,
			},
		}
		byURL := map[string]reconcile.ImportedTicket{}
		for _, tk := range got {
			byURL[tk.URL] = tk
		}
		if diff := cmp.Diff(want, byURL); diff != "" {
			t.Errorf("FeatureTickets() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("onlyRepo limits the read to that repo", func(t *testing.T) {
		t.Parallel()
		m := readyModule(t, resolve, remotes)
		got, err := m.FeatureTickets(t.Context(), "project:x", "beta", nil)
		if err != nil {
			t.Fatalf("FeatureTickets: %v", err)
		}
		if len(got) != 1 || got[0].Repo != "beta" {
			t.Errorf("FeatureTickets(beta) = %+v, want only beta's ticket", got)
		}
	})
}

func TestModule_ImportOffers(t *testing.T) {
	t.Parallel()

	t.Run("sizes an unimported feature and skips reading an imported one", func(t *testing.T) {
		t.Parallel()
		issue := func(n int) tracker.Ticket { return tracker.Ticket{URL: "u", Number: n} }
		alpha := &trackertest.Source{ByFeature: map[string][]tracker.Ticket{
			"project:x": {issue(1)}, "project:y": {issue(2), issue(3)},
		}}
		beta := &trackertest.Source{ByFeature: map[string][]tracker.Ticket{"project:x": {issue(4)}}}
		resolve := trackertest.ByRemote(map[string]tracker.Source{
			"github.com/acme/alpha": alpha, "github.com/acme/beta": beta,
		})
		m := readyModule(t, resolve, map[string]string{
			"acme/alpha": "git@github.com:acme/alpha.git", "acme/beta": "git@github.com:acme/beta.git", "local": "",
		})
		imported := []reconcile.Ticket{{Repo: "acme/alpha", Feature: "project:x"}}

		got, err := m.ImportOffers(t.Context(), nil, imported)
		if err != nil {
			t.Fatalf("ImportOffers: %v", err)
		}
		want := map[string][]repos.ImportOffer{
			"acme/alpha": {{Feature: "project:x", Imported: true}, {Feature: "project:y", Tickets: 2}},
			"acme/beta":  {{Feature: "project:x", Tickets: 1}},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("ImportOffers() mismatch (-want +got):\n%s", diff)
		}
		if reads := alpha.TicketReads(); reads != 1 {
			t.Errorf("ImportOffers() read alpha tickets %d times, want 1", reads)
		}
	})

	t.Run("dispatches on each repo's configured tracker kind", func(t *testing.T) {
		t.Parallel()
		var gotKinds []tracker.Kind
		resolve := func(kind tracker.Kind, _ string) (tracker.Source, error) {
			gotKinds = append(gotKinds, kind)
			return &trackertest.Source{}, nil
		}
		m := readyModule(t, resolve, map[string]string{"alpha": "git@github.com:acme/alpha.git"})
		settings := map[string]derive.RepoSettings{"alpha": {Tracker: "linear"}}

		if _, err := m.ImportOffers(t.Context(), settings, nil); err != nil {
			t.Fatalf("ImportOffers: %v", err)
		}
		if diff := cmp.Diff([]tracker.Kind{"linear"}, gotKinds); diff != "" {
			t.Errorf("ImportOffers() resolved kinds mismatch (-want +got):\n%s", diff)
		}
	})
}
