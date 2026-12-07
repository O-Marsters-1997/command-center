package view

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	launchPath = "/launch"
	reposPath  = "/repos"
)

func launchConsole(f frame, noTicketsTitle string) (option.Option[viewkit.EmptyState], error) {
	features, err := launchFeatures(f)
	if err != nil {
		return option.None[viewkit.EmptyState](), err
	}
	switch {
	case len(f.repos) == 0 && len(f.rows) == 0:
		return option.Some(viewkit.EmptyState{
			Launcher: option.Some(viewkit.Launcher{
				Placeholder: "owner/repo, or a path to a local clone",
				Note:        "Tracking a repo uses your GitHub login. Check it with gh auth status.",
				TrackRepo:   true,
				Features:    features,
			}),
			Kind:  viewkit.EmptyFirstRun,
			Title: "Add a project",
			Body: "Command Centre runs coding agents on your GitHub tickets, one worktree per ticket. " +
				"Start by tracking a repo.",
			Actions: []viewkit.EmptyAction{{Label: "Add a project", Path: reposPath, Key: "⏎", Primary: true}},
			Chips:   []viewkit.FilterChip{},
			Keys: []viewkit.KeyHint{
				{Label: "Go to Projects", Keys: []string{"G", "P"}},
				{Label: "Show shortcuts", Keys: []string{"?"}},
			},
		}), nil
	case len(f.rows) == 0:
		return option.Some(viewkit.EmptyState{
			Launcher: option.Some(viewkit.Launcher{
				Project:     cmp.Or(f.project.Name, "All projects"),
				Placeholder: "Launch a feature…",
				Hint:        fmt.Sprintf("%d ready", len(features)),
				Features:    features,
			}),
			Kind:  viewkit.EmptyFirstRun,
			Title: noTicketsTitle,
			Body: "Launch a feature and its tickets become a graph: agents start on the ones with no blockers, " +
				"and the rest wait for theirs to merge.",
			Actions: []viewkit.EmptyAction{{Label: "Launch a feature", Path: launchPath, Key: "C", Primary: true}},
			Chips:   []viewkit.FilterChip{},
			Keys: []viewkit.KeyHint{
				{Label: "Show ready features", Keys: []string{"C"}},
				{Label: "Search", Keys: []string{"⌘", "K"}},
			},
		}), nil
	}
	return option.None[viewkit.EmptyState](), nil
}

func shownRows(sections []Section) int {
	n := 0
	for _, s := range sections {
		n += len(s.Rows)
	}
	return n
}

func filteredConsole(params Params) option.Option[viewkit.EmptyState] {
	chips := []viewkit.FilterChip{}
	add := func(label string, clear func(*Params)) {
		rest := params
		clear(&rest)
		chips = append(chips, viewkit.FilterChip{Label: label, Path: withQuery(ticketsPath, rest.Query())})
	}
	if params.Project != "" {
		add("Project: "+params.Project, func(p *Params) { p.Project = "" })
	}
	if params.Repo != "" {
		add("Repo: "+params.Repo, func(p *Params) { p.Repo = "" })
	}
	if params.Feature != "" {
		add("Feature: "+params.Feature, func(p *Params) { p.Feature = "" })
	}
	what := "open"
	if params.Filter != SectionUnknown {
		i := slices.IndexFunc(sectionOrder, func(s Section) bool { return s.Key == params.Filter })
		title := string(params.Filter)
		if i >= 0 {
			title = sectionOrder[i].Title
		}
		add("State: "+title, func(p *Params) { p.Filter = SectionUnknown })
		if params.Filter == SectionDone {
			what = "done"
		}
	}
	if len(chips) == 0 {
		return option.None[viewkit.EmptyState]()
	}
	filters := "filter"
	if len(chips) > 1 {
		filters = "filters"
	}
	return option.Some(viewkit.EmptyState{
		Kind:    viewkit.EmptyFiltered,
		Title:   fmt.Sprintf("No %s tickets match", what),
		Body:    fmt.Sprintf("Nothing %s matches all %d %s. Remove one, or clear them.", what, len(chips), filters),
		Actions: []viewkit.EmptyAction{{Label: "Clear filters", Path: ticketsPath, Key: "Esc"}},
		Keys:    []viewkit.KeyHint{},
		Chips:   chips,
		Clear:   ticketsPath,
	})
}
