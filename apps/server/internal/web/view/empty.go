package view

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	launchPath = "/launch"
	reposPath  = "/repos"
)

func launchConsole(f frame, noTicketsTitle string) (option.Option[viewkit.EmptyState], error) {
	if len(f.rows) > 0 {
		return option.None[viewkit.EmptyState](), nil
	}
	features, err := launchFeatures(f)
	if err != nil {
		return option.None[viewkit.EmptyState](), err
	}
	switch {
	case len(f.repos) == 0:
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
	default:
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
}

type Recap struct {
	Title        string      `json:"title"`
	Meta         string      `json:"meta"`
	Since        string      `json:"since"`
	Rows         []LedgerRow `json:"rows"`
	DoneLine     string      `json:"done_line"`
	DonePath     string      `json:"done_path"`
	InsightsPath string      `json:"insights_path"`
}

func shownRows(sections []Section) int {
	n := 0
	for _, s := range sections {
		n += len(s.Rows)
	}
	return n
}

func scopeChips(params Params, path string) []viewkit.FilterChip {
	chips := []viewkit.FilterChip{}
	add := func(label string, clear func(*Params)) {
		chips = append(chips, removeChip(params, path, label, clear))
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
	return chips
}

func removeChip(params Params, path, label string, clear func(*Params)) viewkit.FilterChip {
	clear(&params)
	return viewkit.FilterChip{Label: label, Path: withQuery(path, params.Query())}
}

func filteredConsole(params Params) option.Option[viewkit.EmptyState] {
	chips := scopeChips(params, ticketsPath)
	what := "open"
	if params.Filter != SectionUnknown {
		i := slices.IndexFunc(sectionOrder, func(s Section) bool { return s.Key == params.Filter })
		title := string(params.Filter)
		if i >= 0 {
			title = sectionOrder[i].Title
		}
		chips = append(chips, removeChip(params, ticketsPath, "State: "+title, func(p *Params) { p.Filter = SectionUnknown }))
		if params.Filter == SectionDone {
			what = "done"
		}
	}
	if len(chips) == 0 {
		return option.None[viewkit.EmptyState]()
	}
	return option.Some(viewkit.FilteredEmpty(
		fmt.Sprintf("No %s tickets match", what), "Nothing "+what, ticketsPath, chips))
}

func factoryConsole(f frame, scoped int) (option.Option[viewkit.EmptyState], error) {
	console, err := launchConsole(f, "No tickets yet")
	if err != nil || console.IsSome() {
		return console, err
	}
	if scoped > 0 {
		return option.None[viewkit.EmptyState](), nil
	}
	chips := scopeChips(f.params, factoryPath)
	if len(chips) == 0 {
		return option.None[viewkit.EmptyState](), nil
	}
	return option.Some(viewkit.FilteredEmpty("No tickets match", "Nothing on the floor", factoryPath, chips)), nil
}

func activityConsole(p ActivityParams, clearPath string) option.Option[viewkit.EmptyState] {
	chips := []viewkit.FilterChip{}
	add := func(label string, drop func(*ActivityParams)) {
		rest := p
		drop(&rest)
		rest.Page = 1
		chips = append(chips, viewkit.FilterChip{Label: label, Path: withQuery("/activity", rest.Encode())})
	}
	if p.Query != "" {
		add("Search: "+p.Query, func(a *ActivityParams) { a.Query = "" })
	}
	if p.Outcome != derive.IntentInProgress {
		add("Outcome: "+string(p.Outcome), func(a *ActivityParams) { a.Outcome = derive.IntentInProgress })
	}
	if p.Verb != derive.VerbUnknown {
		add("Action: "+string(p.Verb), func(a *ActivityParams) { a.Verb = derive.VerbUnknown })
	}
	if p.Project != "" {
		add("Project: "+p.Project, func(a *ActivityParams) { a.Project = "" })
	}
	if p.Feature != "" {
		add("Feature: "+p.Feature, func(a *ActivityParams) { a.Feature = "" })
	}
	if p.Range != RangeAny {
		add("Range: "+string(p.Range), func(a *ActivityParams) { a.Range = RangeAny })
	}
	if len(chips) > 0 {
		return option.Some(viewkit.FilteredEmpty("No actions match", "Nothing", clearPath, chips))
	}
	return option.Some(viewkit.EmptyState{
		Kind:  viewkit.EmptyFirstRun,
		Title: "No actions in the last 30 days",
		Body: "Launches, retries, merges and kills show up here as they happen, " +
			"and stay for 30 days.",
		Actions: []viewkit.EmptyAction{{Label: "Launch a feature", Path: launchPath, Key: "C", Primary: true}},
		Chips:   []viewkit.FilterChip{},
		Keys:    []viewkit.KeyHint{{Label: "Show ready features", Keys: []string{"C"}}},
	})
}

func reposConsole() option.Option[viewkit.EmptyState] {
	return option.Some(viewkit.EmptyState{
		Kind:  viewkit.EmptyFirstRun,
		Title: "No repos tracked",
		Body: "Track a repo with the search above, or add a project that groups several, " +
			"and agents can start launching in it.",
		Actions: []viewkit.EmptyAction{},
		Chips:   []viewkit.FilterChip{},
		Keys:    []viewkit.KeyHint{{Label: "Show shortcuts", Keys: []string{"?"}}},
	})
}
