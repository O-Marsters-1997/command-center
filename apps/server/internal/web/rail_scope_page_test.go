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
	if err := repos.New(cctest.Pool(st), nil, nil, nil, nil).CreateProject(t.Context(), repos.NewProject{
		Name: "acme", Hue: 1, Repos: []string{"acme/alpha"}, At: testNow,
	}); err != nil {
		t.Fatalf("CreateProject: %v", err)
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
		for _, f := range railJSON(t, server, "/api/rail?current="+url.QueryEscape(current)).Features {
			for _, item := range f.Working {
				got = append(got, item.Path)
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
}
