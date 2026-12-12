package view_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestHideShipped(t *testing.T) {
	t.Parallel()

	project := view.ScopeEntry{Kind: view.ScopeProject, Value: "acme"}
	rows := []view.Row{
		{Repo: "acme/a", Feature: "old", Glyph: derive.GlyphDone},
		{Repo: "acme/b", Feature: "live", Glyph: derive.GlyphRunning},
		{Repo: "acme/b", Feature: "live", Glyph: derive.GlyphDone},
	}
	offer := func(feature string) []view.FeatureOffer { return []view.FeatureOffer{{Feature: feature}} }
	repo := func(name string, open int, offers []view.FeatureOffer) view.RepoRow {
		return view.RepoRow{FullName: name, Glyph: derive.GlyphDone, OpenTickets: open, Offers: offers}
	}

	tests := []struct {
		name       string
		group      view.RepoGroup
		wantKept   bool
		wantHidden int
	}{
		{
			name:       "a project with settled work and no open tickets is hidden",
			group:      view.RepoGroup{Scope: project, Rows: []view.RepoRow{repo("acme/a", 0, nil)}},
			wantHidden: 1,
		},
		{
			name:     "a new project with no settled work stays",
			group:    view.RepoGroup{Scope: project, Rows: []view.RepoRow{repo("acme/empty", 0, nil)}},
			wantKept: true,
		},
		{
			name:     "a project with an open ticket stays",
			group:    view.RepoGroup{Scope: project, Rows: []view.RepoRow{repo("acme/a", 1, nil)}},
			wantKept: true,
		},
		{
			name:       "a shipped offer is dropped and the repo group stays",
			group:      view.RepoGroup{Rows: []view.RepoRow{repo("acme/a", 0, offer("old"))}},
			wantKept:   true,
			wantHidden: 1,
		},
		{
			name:     "an unfinished feature offer stays",
			group:    view.RepoGroup{Rows: []view.RepoRow{repo("acme/b", 0, offer("live"))}},
			wantKept: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, hidden := view.HideShipped(rows, []view.RepoGroup{tt.group})
			if hidden != tt.wantHidden {
				t.Errorf("HideShipped hidden = %d, want %d", hidden, tt.wantHidden)
			}
			if diff := cmp.Diff(tt.wantKept, len(got) == 1); diff != "" {
				t.Errorf("HideShipped kept the group (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReposSummary(t *testing.T) {
	t.Parallel()

	row := func(g derive.GlyphWord) view.RepoRow { return view.RepoRow{Glyph: g} }
	tests := []struct {
		name   string
		groups []view.RepoGroup
		want   string
	}{
		{"one repo", []view.RepoGroup{{Rows: []view.RepoRow{row(derive.GlyphDone)}}}, "1 repo"},
		{
			"refused and syncing across groups",
			[]view.RepoGroup{
				{Rows: []view.RepoRow{row(derive.GlyphDone), row(derive.GlyphRunning)}},
				{Rows: []view.RepoRow{row(derive.GlyphFailed)}},
			},
			"3 repos · 1 refused · 1 syncing",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, view.ReposSummary(tt.groups)); diff != "" {
				t.Errorf("ReposSummary (-want +got):\n%s", diff)
			}
		})
	}
}
