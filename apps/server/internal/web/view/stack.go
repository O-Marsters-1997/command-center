package view

import (
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type StackLink struct {
	Ref     string           `json:"ref"`
	Title   string           `json:"title"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Label   string           `json:"label"`
	Path    string           `json:"path"`
	Metric  string           `json:"metric"`
	Wave    int              `json:"wave"`
	Current bool             `json:"current"`
}

type StackFold struct {
	Label string      `json:"label"`
	Links []StackLink `json:"links"`
}

type Stack struct {
	Blockers      []StackLink         `json:"blockers"`
	Unlocks       []StackLink         `json:"unlocks"`
	Feature       string              `json:"feature"`
	Project       viewkit.ProjectMark `json:"project"`
	Merged        int                 `json:"merged"`
	Total         int                 `json:"total"`
	MergedPercent int                 `json:"merged_percent"`
	GraphPath     string              `json:"graph_path"`
	BoardPath     string              `json:"board_path"`
	InFlight      []StackLink         `json:"in_flight"`
	Folds         []StackFold         `json:"folds"` // Ready to launch, Blocked, Merged, in that order
}

func (r Row) stackMetric() string {
	switch {
	case r.Alive && r.Elapsed != "":
		return r.Elapsed
	case r.Spend.IsSome() && !r.Spend.Unwrap().Calibrating:
		return r.Spend.Unwrap().Pct
	}
	return ""
}

func buildStack(board Board, row Row) Stack {
	rows := rowsIn(board.Groups)
	byURL := make(map[string]Row, len(rows))
	for _, r := range rows {
		byURL[r.URL] = r
	}
	link := func(ticketURL string) StackLink {
		known := byURL[ticketURL]
		return StackLink{
			Ref: ticketRef(ticketURL), Title: known.Title, Path: viewkit.SessionPath(ticketURL),
			Glyph: known.Glyph, Label: known.Label, Metric: known.stackMetric(),
			Current: ticketURL == row.URL,
		}
	}
	var s Stack
	for _, blocker := range row.BlockedBy {
		s.Blockers = append(s.Blockers, link(blocker))
	}
	for _, r := range rows {
		if slices.Contains(r.BlockedBy, row.URL) {
			s.Unlocks = append(s.Unlocks, link(r.URL))
		}
	}
	if row.Feature == "" {
		return s
	}
	s.Feature = row.Feature
	s.BoardPath = FeaturePath(row.Feature) + "/board"
	s.GraphPath = FeatureGraphPath(row.Feature)
	s.Project = row.Mark()
	var members []Row
	blocking := make(map[derive.TicketURL][]derive.TicketURL)
	for _, r := range rows {
		if r.Feature != row.Feature {
			continue
		}
		members = append(members, r)
		blocking[derive.TicketURL(r.URL)] = derive.TicketURLs(r.BlockedBy)
		s.Total++
		if r.State == derive.PRMerged {
			s.Merged++
		}
	}
	if s.Total > 0 {
		s.MergedPercent = s.Merged * 100 / s.Total
	}
	s.Folds = []StackFold{{Label: "Ready to launch"}, {Label: "Blocked"}, {Label: "Merged"}}
	foldOf := map[derive.GlyphWord]*StackFold{
		derive.GlyphReady: &s.Folds[0], derive.GlyphBlocked: &s.Folds[1], derive.GlyphDone: &s.Folds[2],
	}
	wave := derive.WaveNumbers(blocking)
	for _, r := range members {
		member := link(r.URL)
		member.Wave = wave[derive.TicketURL(r.URL)]
		if group, folded := derive.RailGroup(r.Glyph); group == derive.GroupInFlight && !folded {
			s.InFlight = append(s.InFlight, member)
		} else if fold, ok := foldOf[r.Glyph]; ok {
			fold.Links = append(fold.Links, member)
		}
	}
	return s
}
