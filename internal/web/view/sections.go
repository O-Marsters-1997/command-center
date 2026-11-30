package view

import "github.com/O-Marsters-1997/command-center/internal/plan"

type RowContext string

const (
	ContextFeature RowContext = "feature"
	ContextRepo    RowContext = "repo"
)

type Section struct {
	Key   SectionKey     `json:"key"`
	Glyph plan.GlyphWord `json:"glyph"`
	Stat  string         `json:"stat"`
	Title string         `json:"title"`
	Rows  []Row          `json:"rows"`
}

var sectionOrder = []Section{
	{Key: SectionNeedsYou, Glyph: plan.GlyphAttention, Stat: "need you", Title: "Needs you"},
	{Key: SectionInProgress, Glyph: plan.GlyphRunning, Stat: "in progress", Title: "In progress"},
	{Key: SectionReady, Glyph: plan.GlyphReady, Stat: "ready", Title: "Ready"},
	{Key: SectionBlocked, Glyph: plan.GlyphBlocked, Stat: "blocked", Title: "Blocked"},
	{Key: SectionDone, Glyph: plan.GlyphDone, Stat: "merged", Title: "Done"},
}

func sectionKey(glyph plan.GlyphWord) SectionKey {
	if !plan.OpenGlyph(glyph) {
		return SectionDone
	}
	switch glyph {
	case plan.GlyphFailed, plan.GlyphAttention:
		return SectionNeedsYou
	case plan.GlyphRunning, plan.GlyphPending, plan.GlyphChecking:
		return SectionInProgress
	case plan.GlyphReady:
		return SectionReady
	case plan.GlyphBlocked:
		return SectionBlocked
	case plan.GlyphDone, plan.GlyphUnknown:
	}
	return SectionDone
}

func Sectioned(rows []Row) []Section {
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
		if len(s.Rows) > 0 {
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
		if plan.OpenGlyph(r.Glyph) {
			n++
		}
	}
	return n
}

func filterTabs(sections []Section, params Params) []FilterTab {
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
		if counts[s.Key] == 0 && filter != s.Key {
			continue
		}
		tabs = append(tabs, FilterTab{
			Key: s.Key, Title: s.Title, Count: counts[s.Key], Current: filter == s.Key,
			Path: Params{Filter: s.Key, Project: params.Project, All: true}.PagePath(),
		})
	}
	return tabs
}

func nameDependencies(rows []Row, tickets []plan.Ticket) {
	unlocks := plan.Unlocks(tickets)
	glyphByURL := make(map[string]plan.GlyphWord, len(rows))
	for _, r := range rows {
		glyphByURL[r.URL] = r.Glyph
	}
	for i := range rows {
		r := &rows[i]
		for _, waiter := range unlocks[plan.TicketURL(r.URL)] {
			if _, onBoard := glyphByURL[string(waiter)]; !onBoard {
				continue
			}
			r.Unlocks = append(r.Unlocks, ticketRef(string(waiter)))
		}
		if r.Glyph != plan.GlyphBlocked {
			continue
		}
		for _, blocker := range r.BlockedBy {
			if glyphByURL[blocker] != plan.GlyphDone {
				r.After = append(r.After, ticketRef(blocker))
			}
		}
	}
}
