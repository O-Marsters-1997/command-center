package view

import (
	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
)

type GraphRow struct {
	URL          string           `json:"url"`
	Ref          string           `json:"ref"`
	Title        string           `json:"title"`
	State        plan.State       `json:"state"`
	Reason       string           `json:"reason"`
	Label        string           `json:"label"`
	Detail       string           `json:"detail"`
	Glyph        plan.GlyphWord   `json:"glyph"`
	Alive        bool             `json:"alive"`
	Blocking     []string         `json:"blocking"`
	After        []string         `json:"after"`
	PRNumber     int              `json:"pr_number"`
	Elapsed      string           `json:"elapsed"`
	ChecksPassed int              `json:"checks_passed"`
	ChecksTotal  int              `json:"checks_total"`
	Protected    []plan.PathMatch `json:"protected"`
	SessionPath  string           `json:"session_path"`
}

type GraphGroup struct {
	Root     option.Option[GraphRow] `json:"root"`
	Children []GraphRow              `json:"children"`
}

func graphRow(r Row) GraphRow {
	return GraphRow{
		URL: r.URL, Ref: r.Ticket(), Title: r.Title, State: r.State, Reason: r.Reason, Label: r.Label,
		Detail: r.Detail, Glyph: r.Glyph, Alive: r.Alive, Blocking: r.Blocking, After: r.After,
		PRNumber: r.PRNumber, Elapsed: r.Elapsed, ChecksPassed: r.ChecksPassed, ChecksTotal: r.ChecksTotal,
		Protected: r.Protected, SessionPath: SessionPath(r.URL),
	}
}

func Graph(groups []Group) []GraphGroup {
	result := make([]GraphGroup, 0, len(groups))
	for _, group := range groups {
		converted := GraphGroup{Children: make([]GraphRow, 0, len(group.Children))}
		if group.Root.IsSome() {
			converted.Root = option.Some(graphRow(group.Root.Unwrap()))
		}
		for _, child := range group.Children {
			converted.Children = append(converted.Children, graphRow(child))
		}
		result = append(result, converted)
	}
	return result
}
