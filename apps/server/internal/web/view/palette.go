package view

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type PaletteKind string

const (
	PaletteSession PaletteKind = "session"
	PaletteFeature PaletteKind = "feature"
	PaletteRepo    PaletteKind = "repo"
	PalettePage    PaletteKind = "page"
)

type PaletteEntry struct {
	Kind  PaletteKind      `json:"kind"`
	Glyph derive.GlyphWord `json:"glyph"`
	Title string           `json:"title"`
	Meta  string           `json:"meta"`
	Path  string           `json:"path"`
}

type PaletteGroup struct {
	Label   string         `json:"label"`
	Entries []PaletteEntry `json:"entries"`
}

type Palette struct {
	Groups []PaletteGroup `json:"groups"`
}

func (r *Reader) Palette(ctx context.Context, now time.Time, params RailParams) (Palette, error) {
	f, err := r.loadFrame(ctx, now, Params{Repo: params.Repo, Project: params.Project})
	if err != nil {
		return Palette{}, fmt.Errorf("load frame: %w", err)
	}
	params.Repo = f.params.Repo
	params.Project, params.ProjectRepos = f.project.Name, f.project.Repos
	return paletteFromFrame(f, params), nil
}

func paletteFromFrame(f frame, params RailParams) Palette {
	rows := scopeRailRows(f.rows, params)
	scope := Params{Project: params.Project}
	nav := railNav(f, "")
	var sessions, featureEntries, repos, pages []PaletteEntry

	for _, item := range slices.Concat(nav.Items, nav.Foot) {
		if item.Path != "" {
			pages = append(pages, PaletteEntry{
				Kind: PalettePage, Glyph: derive.GlyphUnknown, Title: item.Label, Meta: item.Key, Path: item.Path,
			})
		}
	}

	features := map[string]derive.GlyphWord{}
	for _, row := range rows {
		if path := viewkit.SessionPath(row.URL); path != "" {
			sessions = append(sessions, PaletteEntry{
				Kind: PaletteSession, Glyph: row.Glyph, Title: cmp.Or(row.Title, row.Ticket()),
				Meta: sessionMeta(row), Path: scope.withScope(path),
			})
		}
		if row.Feature != "" {
			features[row.Feature] = louder(features[row.Feature], row.Glyph)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(features)) {
		featureEntries = append(featureEntries, PaletteEntry{
			Kind: PaletteFeature, Glyph: features[name], Title: name, Meta: "feature",
			Path: scope.withScope(FeaturePath(name)),
		})
	}

	for _, repo := range f.repos {
		if params.Repo != "" && repo.Name != params.Repo {
			continue
		}
		if params.Project != "" && !slices.Contains(params.ProjectRepos, repo.Name) {
			continue
		}
		repos = append(repos, PaletteEntry{
			Kind: PaletteRepo, Glyph: trackedRow(repo, 0).Glyph, Title: repo.Name, Meta: repo.Project,
			Path: RepoPath(repo.Name),
		})
	}
	var groups []PaletteGroup
	for _, g := range []PaletteGroup{
		{Label: "Sessions", Entries: sessions},
		{Label: "Features", Entries: featureEntries},
		{Label: "Repos", Entries: repos},
		{Label: "Pages", Entries: pages},
	} {
		if len(g.Entries) > 0 {
			groups = append(groups, g)
		}
	}
	return Palette{Groups: groups}
}

func sessionMeta(row Row) string {
	if row.Feature == "" {
		return row.Ticket()
	}
	return row.Ticket() + " · " + row.Feature
}

var louderOrder = []derive.GlyphWord{
	derive.GlyphFailed, derive.GlyphAttention, derive.GlyphRunning, derive.GlyphChecking,
}

func louder(current, next derive.GlyphWord) derive.GlyphWord {
	if current == "" {
		return next
	}
	rank := func(g derive.GlyphWord) int {
		if i := slices.Index(louderOrder, g); i >= 0 {
			return i
		}
		return len(louderOrder)
	}
	if rank(next) < rank(current) {
		return next
	}
	return current
}
