package viewkit

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type EmptyKind string

const (
	EmptyFirstRun EmptyKind = "first-run"
	EmptyCaughtUp EmptyKind = "caught-up"
	EmptyFiltered EmptyKind = "filtered"
)

type EmptyAction struct {
	Label   string `json:"label"`
	Path    string `json:"path"`
	Key     string `json:"key"`
	Primary bool   `json:"primary"`
}

type KeyHint struct {
	Label string   `json:"label"`
	Keys  []string `json:"keys"`
}

type FilterChip struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

type LaunchFeature struct {
	Name     string      `json:"name"`
	Title    string      `json:"title"`
	Project  ProjectMark `json:"project"`
	Path     string      `json:"path"`
	Now      int         `json:"now"`
	OnUnlock int         `json:"on_unlock"`
	Tickets  int         `json:"tickets"`
	Waves    int         `json:"waves"`
	Meta     string      `json:"meta"`
}

type Launcher struct {
	Project     string          `json:"project"`
	Placeholder string          `json:"placeholder"`
	Hint        string          `json:"hint"`
	Note        string          `json:"note"`
	TrackRepo   bool            `json:"track_repo"`
	Features    []LaunchFeature `json:"features"`
}

type EmptyState struct {
	Kind     EmptyKind               `json:"kind"`
	Title    string                  `json:"title"`
	Body     string                  `json:"body"`
	Actions  []EmptyAction           `json:"actions"`
	Keys     []KeyHint               `json:"keys"`
	Compact  bool                    `json:"compact"`
	Chips    []FilterChip            `json:"chips"`
	Clear    string                  `json:"clear"`
	Launcher option.Option[Launcher] `json:"launcher"`
}

func FilteredEmpty(title, subject, clear string, chips []FilterChip) EmptyState {
	filters := "filter"
	if len(chips) > 1 {
		filters = "filters"
	}
	return EmptyState{
		Kind:    EmptyFiltered,
		Title:   title,
		Body:    fmt.Sprintf("%s matches all %d %s. Remove one, or clear them.", subject, len(chips), filters),
		Actions: []EmptyAction{{Label: "Clear filters", Path: clear, Key: "Esc"}},
		Keys:    []KeyHint{},
		Chips:   chips,
		Clear:   clear,
	}
}
