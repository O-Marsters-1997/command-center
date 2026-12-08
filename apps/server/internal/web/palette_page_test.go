package web_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func paletteJSON(t *testing.T, target string, st *storepkg.Store) view.Palette {
	t.Helper()
	rec := do(t, newServer(st, testNow), http.MethodGet, target, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200: %s", target, rec.Code, rec.Body)
	}
	var palette view.Palette
	if err := json.Unmarshal([]byte(rec.Body), &palette); err != nil {
		t.Fatalf("GET %s: decode: %v", target, err)
	}
	return palette
}

func paletteEntries(p view.Palette) []view.PaletteEntry {
	var entries []view.PaletteEntry
	for _, g := range p.Groups {
		entries = append(entries, g.Entries...)
	}
	return entries
}

func paletteTitles(p view.Palette, kind view.PaletteKind) []string {
	titles := []string{}
	for _, e := range paletteEntries(p) {
		if e.Kind == kind {
			titles = append(titles, e.Title)
		}
	}
	return titles
}

func TestPalette(t *testing.T) {
	t.Parallel()

	st := track(t, openStore(t), alphaRepo, soloRepo)
	alpha := "https://github.com/acme/alpha/issues/1"
	solo := "https://github.com/acme/solo/issues/4"
	reconciletest.Tickets(t, st,
		storepkg.Ticket{URL: alpha, Repo: "acme/alpha", Branch: "a-1", Feature: "checkout"},
		storepkg.Ticket{URL: solo, Repo: "acme/solo", Branch: "s-4", Feature: "billing"},
	)
	projects := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	if err := projects.CreateProject(t.Context(), repos.NewProject{Name: "acme", At: testNow}); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if err := projects.SetRepoProject(t.Context(), "acme/alpha", "acme"); err != nil {
		t.Fatalf("SetRepoProject: %v", err)
	}
	if err := st.SaveObservation(t.Context(), derive.Observation{ObservedAt: testNow}); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}

	t.Run("lists sessions, features, repos and pages", func(t *testing.T) {
		t.Parallel()
		p := paletteJSON(t, "/api/palette", st)
		want := map[view.PaletteKind][]string{
			view.PaletteSession: {"#1", "#4"},
			view.PaletteFeature: {"billing", "checkout"},
			view.PaletteRepo:    {"acme/alpha", "acme/solo"},
		}
		for kind, titles := range want {
			if diff := cmp.Diff(titles, paletteTitles(p, kind)); diff != "" {
				t.Errorf("%s titles (-want +got):\n%s", kind, diff)
			}
		}
		if got := paletteTitles(p, view.PalettePage); len(got) == 0 {
			t.Error("page entries = none, want the nav pages")
		}
		var labels []string
		for _, g := range p.Groups {
			labels = append(labels, g.Label)
		}
		if diff := cmp.Diff([]string{"Sessions", "Features", "Repos", "Pages"}, labels); diff != "" {
			t.Errorf("group labels (-want +got):\n%s", diff)
		}
		for _, e := range paletteEntries(p) {
			if e.Kind == view.PaletteSession && e.Title == "#1" {
				if e.Path != "/s/acme/alpha/1" {
					t.Errorf("session path = %q, want /s/acme/alpha/1", e.Path)
				}
				if e.Meta != "#1 · checkout" {
					t.Errorf("session meta = %q, want %q", e.Meta, "#1 · checkout")
				}
			}
		}
	})

	t.Run("narrows to the current project", func(t *testing.T) {
		t.Parallel()
		p := paletteJSON(t, "/api/palette?current=/tickets?project=acme", st)
		if diff := cmp.Diff([]string{"#1"}, paletteTitles(p, view.PaletteSession)); diff != "" {
			t.Errorf("session titles (-want +got):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"acme/alpha"}, paletteTitles(p, view.PaletteRepo)); diff != "" {
			t.Errorf("repo titles (-want +got):\n%s", diff)
		}
	})
}
