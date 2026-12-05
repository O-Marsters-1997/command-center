package view

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	ScopeProject = "project"
	ScopeRepo    = "repo"
	ScopeAll     = "all"
)

type ScopeEntry struct {
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Value string `json:"value"`
	Path  string `json:"path"`
}

func ScopeList(projects []repos.Project, repos []repos.Repo) []ScopeEntry {
	entries := make([]ScopeEntry, 0, len(projects)+len(repos))
	for _, p := range projects {
		entries = append(entries, ScopeEntry{
			Label: p.Name, Kind: ScopeProject, Value: p.Name, Path: withQuery(ticketsPath, Params{Project: p.Name}.Query()),
		})
	}
	slices.SortFunc(entries, func(a, b ScopeEntry) int {
		return compareFold(a.Label, b.Label)
	})
	var loose []ScopeEntry
	for _, r := range repos {
		if r.Project != "" {
			continue
		}
		loose = append(loose, ScopeEntry{
			Label: r.Name, Kind: ScopeRepo, Value: r.Name, Path: withQuery(ticketsPath, Params{Repo: r.Name}.Query()),
		})
	}
	slices.SortFunc(loose, func(a, b ScopeEntry) int { return strings.Compare(a.Label, b.Label) })
	return append(entries, loose...)
}

const maxScopeKeys = 10

type ScopeChoice struct {
	ScopeEntry `tstype:",extends"`
	Key        string `json:"key"`
	Running    string `json:"running"`
	Current    bool   `json:"current"`
}

func scopeChoices(entries []ScopeEntry, project, repo string, rows []Row) []ScopeChoice {
	all := ScopeEntry{Label: allProjects, Kind: ScopeAll, Path: ticketsPath}
	choices := make([]ScopeChoice, 0, len(entries)+1)
	for i, e := range slices.Concat([]ScopeEntry{all}, entries) {
		c := ScopeChoice{ScopeEntry: e, Running: runningLabel(runningIn(rows, e))}
		if i < maxScopeKeys {
			c.Key = "⌘" + strconv.Itoa(i)
		}
		c.Current = (e.Kind == ScopeAll && project == "" && repo == "") ||
			(e.Kind == ScopeProject && e.Value == project) ||
			(e.Kind == ScopeRepo && project == "" && e.Value == repo)
		choices = append(choices, c)
	}
	return choices
}

func runningIn(rows []Row, e ScopeEntry) int {
	n := 0
	for _, r := range rows {
		inScope := e.Kind == ScopeAll ||
			(e.Kind == ScopeProject && r.Project == e.Value) ||
			(e.Kind == ScopeRepo && r.Repo == e.Value)
		if inScope && r.Glyph == derive.GlyphRunning {
			n++
		}
	}
	return n
}

func runningLabel(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d running", n)
}

func (r Row) Mark() viewkit.ProjectMark {
	return viewkit.ProjectMark{Name: r.Project}
}

func featureTitle(r Row) string {
	return strings.TrimPrefix(cmp.Or(r.Feature, r.Repo), "project:")
}

func compareMarks(a, b viewkit.ProjectMark) int {
	return cmp.Or(compareFold(a.Name, b.Name), cmp.Compare(a.Name, b.Name))
}

func compareFold(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }

func hues() []int {
	var all []int
	for hue := repos.MinHue; hue <= repos.MaxHue; hue++ {
		all = append(all, hue)
	}
	return all
}

func leastUsedHue(projects []repos.Project) int {
	var uses [repos.MaxHue + 1]int
	for _, p := range projects {
		uses[p.Hue]++
	}
	best := repos.MinHue
	for hue := repos.MinHue; hue <= repos.MaxHue; hue++ {
		if uses[hue] < uses[best] {
			best = hue
		}
	}
	return best
}
