package view

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type Action struct {
	Label   string      `json:"label"`
	Verb    derive.Verb `json:"verb"`
	Path    string      `json:"path"`
	Primary bool        `json:"primary"`
}

type InboxItem struct {
	Ref     string           `json:"ref"`
	Path    string           `json:"path"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Word    string           `json:"word"`
	Title   string           `json:"title"`
	Reason  string           `json:"reason"`
	Meta    []string         `json:"meta"`
	Actions []Action         `json:"actions"`
}

type RunningItem struct {
	Ref     string `json:"ref"`
	Path    string `json:"path"`
	Title   string `json:"title"`
	Tail    string `json:"tail"`
	Elapsed string `json:"elapsed"`
	Cost    string `json:"cost"`
}

type NextItem struct {
	Ref     string           `json:"ref"`
	Path    string           `json:"path"`
	Title   string           `json:"title"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Word    string           `json:"word"`
	Detail  string           `json:"detail"`
	Actions []Action         `json:"actions"`
}

type FeatureProgress struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Line    string `json:"line"`
	Pct     int    `json:"pct"`
	Running string `json:"running"`
}

type MergedItem struct {
	Ref   string `json:"ref"`
	Path  string `json:"path"`
	Title string `json:"title"`
	Meta  string `json:"meta"`
}

type Usage struct {
	Spend  []viewkit.Figure `json:"spend"`
	Limits []Limit          `json:"limits"`
}

type HomeEmpty struct {
	Needs   string `json:"needs"`
	Running string `json:"running"`
	Next    string `json:"next"`
}

const (
	homeNextMax   = 5
	homeMergedMax = 5
)

func (r *Reader) Home(ctx context.Context, now time.Time) (Home, error) {
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return Home{}, fmt.Errorf("load frame: %w", err)
	}
	chrome := f.chrome
	chrome.Home = true
	console, err := launchConsole(f, "Launch your first feature")
	if err != nil {
		return Home{}, fmt.Errorf("build empty state: %w", err)
	}
	chrome.LaunchInPage = console.IsSome()
	home := Home{
		Chrome:   chrome,
		Console:  console,
		Needs:    []InboxItem{},
		Running:  []RunningItem{},
		Next:     []NextItem{},
		Features: homeFeatures(f.rows),
		Merged:   homeMerged(f.rows, now),
		Usage: Usage{
			Spend: []viewkit.Figure{
				{Label: "This five-hour window", Value: dollars(f.spent.CCUSD[agentlog.FiveHour])},
				{Label: "This week", Value: dollars(f.spent.CCUSD[agentlog.SevenDay])},
			},
			Limits: nonNil(chrome.Limits),
		},
		Empty: HomeEmpty{Needs: "Nothing needs you.", Running: "Nothing is running.", Next: "Nothing is queued."},
	}
	for _, row := range homeRows(f.rows, RailNeedsYou) {
		home.Needs = append(home.Needs, inboxItem(row, now))
	}
	for _, row := range homeRows(f.rows, RailRunning) {
		home.Running = append(home.Running, RunningItem{
			Ref: row.Ticket(), Path: sessionPath(row), Title: row.Title, Tail: row.Last,
			Elapsed: shortAge(time.Duration(row.ElapsedSeconds) * time.Second), Cost: row.Cost,
		})
	}
	for _, row := range homeRows(f.rows, RailQueued) {
		if (row.Glyph == derive.GlyphReady || row.Glyph == derive.GlyphBlocked) && len(home.Next) < homeNextMax {
			home.Next = append(home.Next, NextItem{
				Ref: row.Ticket(), Path: sessionPath(row), Title: row.Title, Glyph: row.Glyph, Word: row.Label,
				Detail: cmp.Or(row.Detail, row.Label), Actions: rowActions(row),
			})
		}
	}
	if len(home.Needs) > 0 && len(home.Needs[0].Actions) > 0 {
		home.Needs[0].Actions[0].Primary = true
	}
	home.Sub = homeSub(len(home.Needs), len(home.Running))
	return home, nil
}

func homeSub(needs, running int) string {
	return fmt.Sprintf("%d need you, %d running.", needs, running)
}

func dollars(v float64) string { return fmt.Sprintf("$%.2f", v) }

func sessionPath(r Row) string { return cmp.Or(viewkit.SessionPath(r.URL), ticketsPath) }

func homeRows(rows []Row, key RailGroupKey) []Row {
	var out []Row
	for _, r := range rows {
		if got, ok := railGroupOf(r); ok && got == key {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b Row) int {
		return cmp.Or(
			cmp.Compare(glyphRank(a.Glyph), glyphRank(b.Glyph)),
			cmp.Compare(a.Repo, b.Repo),
			cmp.Compare(refNumber(a.URL), refNumber(b.URL)),
			cmp.Compare(a.URL, b.URL),
		)
	})
	return out
}

func inboxItem(r Row, now time.Time) InboxItem {
	meta := []string{r.Repo}
	if feature := featureTitle(r); feature != "" {
		meta = append(meta, feature)
	}
	if age := railTrail(r, RailNeedsYou, now); age != "" {
		meta = append(meta, age)
	}
	return InboxItem{
		Ref: r.Ticket(), Path: sessionPath(r), Glyph: r.Glyph, Word: r.Label, Title: r.Title,
		Reason: cmp.Or(r.Question, r.Detail, r.Reason), Meta: meta, Actions: rowActions(r),
	}
}

func rowActions(r Row) []Action {
	actions := []Action{}
	verbPath := withQuery("/api/verb", url.Values{"ticket": {r.URL}}.Encode())
	for _, b := range r.VerbButtons() {
		if b.Available && !b.Pending && b.Section != SectionDanger {
			actions = append(actions, Action{Label: actionLabel(b.Verb), Verb: b.Verb, Path: verbPath})
		}
	}
	return actions
}

func actionLabel(verb derive.Verb) string {
	if words, ok := intentWords[verb]; ok {
		return words.action
	}
	s := string(verb)
	return strings.ToUpper(s[:1]) + s[1:]
}

func homeFeatures(rows []Row) []FeatureProgress {
	type tally struct{ total, done, running int }
	byFeature := map[string]*tally{}
	for _, r := range rows {
		if r.Feature == "" {
			continue
		}
		t := byFeature[r.Feature]
		if t == nil {
			t = &tally{}
			byFeature[r.Feature] = t
		}
		t.total++
		switch r.Glyph {
		case derive.GlyphDone:
			t.done++
		case derive.GlyphRunning, derive.GlyphChecking:
			t.running++
		}
	}
	out := []FeatureProgress{}
	for name, t := range byFeature {
		if t.done == t.total {
			continue
		}
		p := FeatureProgress{
			Name: name, Path: FeaturePath(name), Pct: t.done * 100 / t.total,
			Line: fmt.Sprintf("%d of %d merged", t.done, t.total),
		}
		if t.running > 0 {
			p.Running = fmt.Sprintf("%d running", t.running)
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b FeatureProgress) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

func homeMerged(rows []Row, now time.Time) []MergedItem {
	var merged []Row
	for _, r := range rows {
		if r.State == derive.PRMerged {
			merged = append(merged, r)
		}
	}
	slices.SortFunc(merged, func(a, b Row) int { return cmp.Compare(b.Updated.Stamp, a.Updated.Stamp) })
	out := []MergedItem{}
	for _, r := range merged[:min(len(merged), homeMergedMax)] {
		item := MergedItem{Ref: r.Ticket(), Path: sessionPath(r), Title: r.Title, Meta: r.Repo}
		if at, err := time.Parse(time.RFC3339, r.Updated.Stamp); err == nil {
			item.Meta += " · " + shortAge(now.Sub(at))
		}
		out = append(out, item)
	}
	return out
}
