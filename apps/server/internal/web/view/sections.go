package view

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type RowContext string

const (
	ContextFeature RowContext = "feature"
	ContextRepo    RowContext = "repo"
)

type Section struct {
	Key   SectionKey       `json:"key"`
	Glyph derive.GlyphWord `json:"glyph"`
	Stat  string           `json:"stat"`
	Title string           `json:"title"`
	Rows  []Row            `json:"rows"`
	Empty string           `json:"empty"`
}

var sectionOrder = []Section{
	{
		Key: SectionNeedsYou, Glyph: derive.GlyphAttention, Stat: "need you", Title: "Needs you",
		Empty: "Nothing needs you.",
	},
	{
		Key: SectionInProgress, Glyph: derive.GlyphRunning, Stat: "in progress", Title: "In progress",
		Empty: "No agents running.",
	},
	{
		Key: SectionReady, Glyph: derive.GlyphReady, Stat: "ready", Title: "Ready",
		Empty: "Nothing ready to launch.",
	},
	{
		Key: SectionBlocked, Glyph: derive.GlyphBlocked, Stat: "blocked", Title: "Blocked",
		Empty: "Nothing waits on a blocker.",
	},
	{Key: SectionDone, Glyph: derive.GlyphDone, Stat: "merged", Title: "Done", Empty: "Nothing merged yet."},
}

func sectionKey(glyph derive.GlyphWord) SectionKey {
	if !derive.OpenGlyph(glyph) {
		return SectionDone
	}
	switch glyph {
	case derive.GlyphFailed, derive.GlyphAttention:
		return SectionNeedsYou
	case derive.GlyphRunning, derive.GlyphPending, derive.GlyphChecking:
		return SectionInProgress
	case derive.GlyphReady:
		return SectionReady
	case derive.GlyphBlocked:
		return SectionBlocked
	case derive.GlyphDone, derive.GlyphUnknown:
	}
	return SectionDone
}

func Sectioned(rows []Row) []Section { return sectioned(rows, false) }

func Columns(rows []Row) []Section { return sectioned(rows, true) }

func sectioned(rows []Row, keepEmpty bool) []Section {
	var out []Section
	for _, s := range sectionOrder {
		if s.Key == SectionReady {
			s.Title = "Ready to launch"
		}
		for _, r := range rows {
			if sectionKey(r.Glyph) == s.Key {
				s.Rows = append(s.Rows, r)
			}
		}
		if keepEmpty || len(s.Rows) > 0 {
			out = append(out, s)
		}
	}
	return out
}

type FilterTab struct {
	Key     SectionKey `json:"key"`
	Title   string     `json:"title"`
	Path    string     `json:"path"`
	Count   int        `json:"count"`
	Current bool       `json:"current"`
}

func filterSections(sections []Section, filter SectionKey) []Section {
	if filter == SectionUnknown {
		return sections
	}
	var out []Section
	for _, s := range sections {
		if s.Key == filter {
			out = append(out, s)
		}
	}
	return out
}

func openCount(rows []Row) int {
	n := 0
	for _, r := range rows {
		if derive.OpenGlyph(r.Glyph) {
			n++
		}
	}
	return n
}

func filterTabs(sections []Section, params Params, doneTotal int) []FilterTab {
	filter := params.Filter
	total := 0
	counts := make(map[SectionKey]int, len(sections))
	for _, s := range sections {
		counts[s.Key] = len(s.Rows)
		total += openCount(s.Rows)
	}
	tabs := []FilterTab{{
		Key: SectionUnknown, Title: "All", Path: params.withScope(ticketsPath), Count: total,
		Current: filter == SectionUnknown,
	}}
	for _, s := range sectionOrder {
		if s.Key == SectionDone || counts[s.Key] == 0 && filter != s.Key {
			continue
		}
		tabs = append(tabs, FilterTab{
			Key: s.Key, Title: s.Title, Count: counts[s.Key], Current: filter == s.Key,
			Path: Params{Filter: s.Key, Project: params.Project, All: true}.PagePath(),
		})
	}
	return append(tabs, FilterTab{
		Key: SectionDone, Title: "Done", Count: doneTotal, Current: filter == SectionDone,
		Path: Params{Filter: SectionDone, Project: params.Project, All: true}.PagePath(),
	})
}

func nameDependencies(rows []Row, tickets []derive.Ticket) {
	unlocks := derive.Unlocks(tickets)
	glyphByURL := make(map[string]derive.GlyphWord, len(rows))
	for _, r := range rows {
		glyphByURL[r.URL] = r.Glyph
	}
	for i := range rows {
		r := &rows[i]
		for _, waiter := range unlocks[derive.TicketURL(r.URL)] {
			if _, onBoard := glyphByURL[string(waiter)]; !onBoard {
				continue
			}
			r.Unlocks = append(r.Unlocks, ticketRef(string(waiter)))
		}
		if r.Glyph != derive.GlyphBlocked {
			continue
		}
		for _, blocker := range r.BlockedBy {
			if glyphByURL[blocker] != derive.GlyphDone {
				r.After = append(r.After, ticketRef(blocker))
			}
		}
	}
}
