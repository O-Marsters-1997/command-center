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
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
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
	Ref     string           `json:"ref"`
	Path    string           `json:"path"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Word    string           `json:"word"`
	Title   string           `json:"title"`
	Tail    string           `json:"tail"`
	Elapsed string           `json:"elapsed"`
	Cost    string           `json:"cost"`
}

type HomeCounts struct {
	Needs   int `json:"needs"`
	Running int `json:"running"`
	Next    int `json:"next"`
}

type MergedItem struct {
	Ref   string `json:"ref"`
	Path  string `json:"path"`
	Title string `json:"title"`
	Meta  string `json:"meta"`
}

type UsageSpent struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub"`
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

type Usage struct {
	Title  string     `json:"title"`
	Note   string     `json:"note"`
	Spent  UsageSpent `json:"spent"`
	Limits []Limit    `json:"limits"`
}

type HomeEmpty struct {
	Needs   string `json:"needs"`
	Running string `json:"running"`
	Next    string `json:"next"`
}

const (
	homeNextMax   = 5
	homeRecapRows = 8
	homeRecapDays = 7
	homeMerged    = 4
	homeWindow    = 5 * time.Hour
	insightsPath  = "/insights"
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
		Features: homeFeatures(f.rows, f.snap),
		Recap:    option.None[Recap](),
		Merged:   []MergedItem{},
		Usage: Usage{
			Title:  "Usage",
			Note:   "Launching pauses when the five-hour limit is spent.",
			Spent:  UsageSpent{Label: "Spent this window", Value: dollars(f.spent.CCUSD[agentlog.FiveHour])},
			Limits: nonNil(chrome.Limits),
		},
		Empty: HomeEmpty{Needs: "Nothing needs you.", Running: "Nothing is running.", Next: "Nothing is queued."},
	}
	for _, row := range homeRows(f.rows, RailNeedsYou) {
		home.Needs = append(home.Needs, inboxItem(row, now))
	}
	for _, row := range homeRows(f.rows, RailRunning) {
		home.Running = append(home.Running, RunningItem{
			Ref: row.Ticket(), Path: sessionPath(row), Glyph: row.Glyph, Word: row.Label, Title: row.Title, Tail: row.Last,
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
	home.Counts = HomeCounts{Needs: len(home.Needs), Running: len(home.Running), Next: len(home.Next)}
	if len(f.repos) == 0 {
		return home, nil
	}
	if err := r.homeMerged(ctx, now, &home, f.spent.CCUSD[agentlog.FiveHour]); err != nil {
		return Home{}, err
	}
	settled, err := r.homeSettled(ctx, now)
	if err != nil {
		return Home{}, err
	}
	caughtUp := settled.all.Total > 0 && (console.IsSome() || openCount(f.rows) == 0)
	if caughtUp {
		home.Console = option.Some(settled.caughtUpConsole(now))
		home.Sub = settled.caughtUpSub()
		home.LaunchInPage = true
	}
	home.Recap = settled.recap(now, caughtUp)
	return home, nil
}

func (r *Reader) homeMerged(ctx context.Context, now time.Time, home *Home, windowSpend float64) error {
	recent, err := r.reconcile.SettledTickets(ctx, reconcile.SettledQuery{Limit: homeMerged})
	if err != nil {
		return fmt.Errorf("load recently merged: %w", err)
	}
	for _, s := range recent.Tickets {
		if s.Outcome != reconcile.SettledMerged {
			continue
		}
		meta := shortAge(now.Sub(s.SettledAt)) + " ago"
		if n, ok := s.PRNumber.Get(); ok {
			meta = fmt.Sprintf("PR #%d · %s", n, meta)
		}
		home.Merged = append(home.Merged, MergedItem{
			Ref: ticketRef(s.URL), Path: cmp.Or(viewkit.SessionPath(s.URL), ticketsPath), Title: s.Title, Meta: meta,
		})
	}
	since := option.Some(now.Add(-homeWindow))
	window, err := r.reconcile.SettledTickets(ctx, reconcile.SettledQuery{Since: since, Limit: 1})
	if err != nil {
		return fmt.Errorf("load merges in the window: %w", err)
	}
	home.Usage.Spent.Sub = fmt.Sprintf("%d merged", window.Merged)
	if window.Merged > 0 {
		home.Usage.Spent.Sub += " · " + dollars(windowSpend/float64(window.Merged)) + " per merge"
	}
	return nil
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

func currentWave(feature string, snap derive.Snapshot, rows []Row) string {
	settled := map[string]bool{}
	for _, r := range rows {
		settled[r.URL] = r.Glyph == derive.GlyphDone
	}
	waves := derive.Waves(feature, snap)
	for _, w := range waves {
		for _, url := range w.Tickets {
			if !settled[string(url)] {
				return fmt.Sprintf("Wave %d of %d", w.N, len(waves))
			}
		}
	}
	return ""
}

func homeFeatures(rows []Row, snap derive.Snapshot) []FeatureProgress {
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
		if wave := currentWave(name, snap, rows); wave != "" {
			p.Line += " · " + wave
		}
		if t.running > 0 {
			p.Running = fmt.Sprintf("%d running", t.running)
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b FeatureProgress) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

type homeSettled struct {
	since reconcile.SettledPage
	all   reconcile.SettledPage
	label string
}

func (r *Reader) homeSettled(ctx context.Context, now time.Time) (homeSettled, error) {
	visit, err := r.reconcile.LastVisit(ctx)
	if err != nil {
		return homeSettled{}, fmt.Errorf("load last visit: %w", err)
	}
	since := visit.UnwrapOr(now.AddDate(0, 0, -homeRecapDays))
	got, err := r.reconcile.SettledTickets(ctx, reconcile.SettledQuery{Since: option.Some(since), Limit: homeRecapRows})
	if err != nil {
		return homeSettled{}, fmt.Errorf("load recap tickets: %w", err)
	}
	all, err := r.reconcile.SettledTickets(ctx, reconcile.SettledQuery{Limit: 1})
	if err != nil {
		return homeSettled{}, fmt.Errorf("load done tickets: %w", err)
	}
	return homeSettled{since: got, all: all, label: since.In(now.Location()).Format("Mon 15:04")}, nil
}

func (h homeSettled) recap(now time.Time, caughtUp bool) option.Option[Recap] {
	if h.since.Total == 0 {
		return option.None[Recap]()
	}
	title := counted(h.since.Total, "ticket", "tickets") + " settled since you were last here"
	if caughtUp {
		title = "Since you were last here"
	}
	meta := fmt.Sprintf("%d merged", h.since.Merged)
	if h.since.Closed > 0 {
		meta += fmt.Sprintf(", %d closed", h.since.Closed)
	}
	rows := make([]LedgerRow, len(h.since.Tickets))
	for i, s := range h.since.Tickets {
		rows[i] = ledgerRow(s, Params{}, now)
	}
	return option.Some(Recap{
		Title:        title,
		Meta:         fmt.Sprintf("%s · %s · since %s", meta, dollars(h.since.CostUSD), h.label),
		Since:        h.label,
		Rows:         rows,
		DoneLine:     "See all " + counted(h.all.Total, "done ticket", "done tickets"),
		DonePath:     Params{}.doneTabPath(),
		InsightsPath: insightsPath,
	})
}

func (h homeSettled) caughtUpSub() string {
	if h.since.Total == 0 {
		return "All caught up"
	}
	return fmt.Sprintf("All caught up · %s settled since %s", counted(h.since.Total, "ticket", "tickets"), h.label)
}

func (h homeSettled) caughtUpConsole(now time.Time) viewkit.EmptyState {
	body := "Nothing needs you, and no agent is running or queued."
	if h.since.Total > 0 {
		body += fmt.Sprintf(" %s settled since %s; the last %s ago.",
			counted(h.since.Total, "ticket", "tickets"), h.label, shortAge(now.Sub(h.all.Tickets[0].SettledAt)))
	}
	return viewkit.EmptyState{
		Kind:    viewkit.EmptyCaughtUp,
		Title:   "All caught up",
		Body:    body,
		Compact: true,
		Actions: []viewkit.EmptyAction{
			{Label: "Launch a feature", Path: launchPath, Key: "C", Primary: true},
			{Label: "Open done tickets", Path: Params{}.doneTabPath()},
		},
		Chips: []viewkit.FilterChip{},
		Keys: []viewkit.KeyHint{
			{Label: "Show ready features", Keys: []string{"C"}},
			{Label: "Search", Keys: []string{"⌘", "K"}},
		},
	}
}
