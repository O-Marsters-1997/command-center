package web_test

import (
	"net/url"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func testRailProjectScope(t *testing.T) {
	t.Parallel()

	st := track(t, openStore(t), alphaRepo, soloRepo)
	alpha := "https://github.com/acme/alpha/issues/1"
	solo := "https://github.com/acme/solo/issues/4"
	tickets := []storepkg.Ticket{
		{URL: alpha, Repo: "acme/alpha", Branch: "a-1"},
		{URL: solo, Repo: "acme/solo", Branch: "s-4"},
	}
	reconciletest.Tickets(t, st, tickets...)
	module := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	if err := module.CreateProject(t.Context(), repos.NewProject{Name: "acme", At: testNow}); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if err := module.SetRepoProject(t.Context(), "acme/alpha", "acme"); err != nil {
		t.Fatalf("SetRepoProject: %v", err)
	}
	obs := derive.Observation{ObservedAt: testNow, Runs: map[derive.TicketURL]derive.RunObservation{}}
	for i, u := range []string{alpha, solo} {
		reconciletest.Run(t, st, reconciletest.RunOpts{
			TicketURL: u, Kind: "agent", PromptHash: "hash",
			Pgid: 100 + i, StartedAt: testNow, LogPath: "/state/runs/x.jsonl",
		})
		obs.Runs[derive.TicketURL(u)] = derive.RunObservation{Alive: true}
	}
	if err := st.SaveObservation(t.Context(), obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	server := newServer(st, testNow)

	paths := func(current string) []string {
		var got []string
		for _, g := range railJSON(t, server, "/api/rail?current="+url.QueryEscape(current)).Groups {
			if g.Key != view.RailRunning {
				continue
			}
			for _, row := range g.Rows {
				got = append(got, row.Path)
			}
		}
		slices.Sort(got)
		return got
	}

	if diff := cmp.Diff([]string{"/s/acme/alpha/1?project=acme"}, paths("/tickets?project=acme")); diff != "" {
		t.Errorf("scoped rail paths mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"/s/acme/alpha/1", "/s/acme/solo/4"}, paths("/tickets")); diff != "" {
		t.Errorf("unscoped rail paths mismatch (-want +got):\n%s", diff)
	}

	nav := railJSON(t, server, "/api/rail?current="+url.QueryEscape("/tickets?project=acme")).Nav
	type choice struct{ Label, Key, Running string }
	var got []choice
	for _, s := range nav.Scopes {
		if s.Current {
			got = append(got, choice{s.Label, s.Key, s.Running})
		}
	}
	if diff := cmp.Diff([]choice{{"acme", "⌘1", "1 running"}}, got); diff != "" {
		t.Errorf("current scope choice mismatch (-want +got):\n%s", diff)
	}
	if nav.Scopes[0].Label != "All projects" || nav.Scopes[0].Key != "⌘0" || nav.Scopes[0].Running != "2 running" {
		t.Errorf("first scope = %+v, want All projects on ⌘0 with 2 running", nav.Scopes[0])
	}
}
