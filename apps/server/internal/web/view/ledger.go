package view

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type DoneRange string

const (
	DoneRange7d  DoneRange = "7d"
	DoneRange30d DoneRange = "30d"
	DoneRange90d DoneRange = "90d"
	DoneRangeAll DoneRange = "all"
)

const donePageSize = 50

type doneRangeSpec struct {
	Range DoneRange
	Label string
	Days  int
}

var doneRanges = []doneRangeSpec{
	{DoneRange7d, "7d", 7},
	{DoneRange30d, "30d", 30},
	{DoneRange90d, "90d", 90},
	{DoneRangeAll, "All time", 0},
}

func specOf(r DoneRange) (doneRangeSpec, bool) {
	i := slices.IndexFunc(doneRanges, func(d doneRangeSpec) bool { return d.Range == r })
	if i < 0 {
		return doneRangeSpec{}, false
	}
	return doneRanges[i], true
}

type LedgerRow struct {
	Ref          string           `json:"ref"`
	Path         string           `json:"path"`
	Title        string           `json:"title"`
	Glyph        derive.GlyphWord `json:"glyph"`
	Outcome      string           `json:"outcome"`
	Facts        string           `json:"facts"`
	FeatureTitle string           `json:"feature_title"`
	Repo         string           `json:"repo"`
	Spend        viewkit.Spend    `json:"spend"`
	Age          Age              `json:"age"`
}

type SettledSummary struct {
	Outcome       string        `json:"outcome"`
	PR            string        `json:"pr"`
	PRPath        string        `json:"pr_path"`
	LaunchToMerge string        `json:"launch_to_merge"`
	PushesToGreen string        `json:"pushes_to_green"`
	Spend         viewkit.Spend `json:"spend"`
	Settled       Age           `json:"settled"`
}

func settledSummary(s reconcile.SettledTicket, now time.Time, week spend.Factor) SettledSummary {
	summary := SettledSummary{
		Outcome: "Closed, not merged", LaunchToMerge: "—", PushesToGreen: "—", Spend: viewkit.SpendOf(s.CostUSD, week),
		Settled: Age{Age: shortAge(now.Sub(s.SettledAt)), Stamp: s.SettledAt.UTC().Format(time.RFC3339)},
	}
	if s.Outcome == reconcile.SettledMerged {
		summary.Outcome = "Merged"
	}
	if n, ok := s.PRNumber.Get(); ok {
		summary.PR = "#" + strconv.Itoa(n)
		if base, _, ok := strings.Cut(s.URL, "/issues/"); ok {
			summary.PRPath = fmt.Sprintf("%s/pull/%d", base, n)
		}
	}
	if d, ok := s.LaunchToMerge.Get(); ok {
		summary.LaunchToMerge = clockSpan(d)
	}
	if n, ok := s.PushesToGreen.Get(); ok {
		summary.PushesToGreen = strconv.Itoa(n)
	}
	return summary
}

type Pager struct {
	Line  string `json:"line"`
	Newer string `json:"newer"`
	Older string `json:"older"`
}

type DoneTab struct {
	Summary  string             `json:"summary"`
	Rows     []LedgerRow        `json:"rows"`
	Ranges   []viewkit.ScopeTab `json:"ranges"`
	Features []viewkit.ScopeTab `json:"features"`
	Pager    Pager              `json:"pager"`
}

type DoneLink struct {
	Title string `json:"title"`
	Meta  string `json:"meta"`
	Path  string `json:"path"`
}

func normalizeRange(s string) DoneRange {
	r := DoneRange(s)
	if _, ok := specOf(r); !ok || r == DoneRange30d {
		return ""
	}
	return r
}

func (r DoneRange) since(now time.Time) option.Option[time.Time] {
	spec, _ := specOf(r.effective())
	if spec.Days == 0 {
		return option.None[time.Time]()
	}
	return option.Some(now.AddDate(0, 0, -spec.Days))
}

func (r DoneRange) effective() DoneRange { return cmp.Or(r, DoneRange30d) }

func (v Params) page() int { return max(v.Page, 1) }

func (v Params) donePath(edit func(*Params)) string {
	edit(&v)
	return withQuery(ticketsPath, v.Query())
}

func (v Params) doneTabPath() string {
	return Params{Filter: SectionDone, Project: v.Project, Repo: v.Repo, Feature: v.Feature, All: true}.PagePath()
}

func counted(n int, one, many string) string { return fmt.Sprintf("%d %s", n, plural(n, one, many)) }

func clockSpan(d time.Duration) string {
	minutes := int(d.Round(time.Minute).Minutes())
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	return fmt.Sprintf("%dh %02dm", minutes/60, minutes%60)
}

func ledgerRow(s reconcile.SettledTicket, params Params, now time.Time, week spend.Factor) LedgerRow {
	outcome, facts := "Closed, not merged", "PR closed without merging · worktree freed"
	if s.Outcome == reconcile.SettledMerged {
		outcome = "Merged"
		var parts []string
		if d, ok := s.LaunchToMerge.Get(); ok {
			parts = append(parts, clockSpan(d)+" launch to merge")
		}
		if n, ok := s.PushesToGreen.Get(); ok {
			parts = append(parts, counted(n, "push", "pushes")+" to green")
		}
		if s.Runs > 0 {
			parts = append(parts, counted(s.Runs, "run", "runs"))
		}
		facts = strings.Join(parts, " · ")
	}
	row := Row{Feature: s.Feature, Repo: s.Repo}
	return LedgerRow{
		Ref: ticketRef(s.URL), Title: s.Title, Glyph: derive.GlyphDone, Outcome: outcome, Facts: facts,
		Path:         params.withScope(cmp.Or(viewkit.SessionPath(s.URL), ticketsPath)),
		FeatureTitle: featureTitle(row), Repo: s.Repo, Spend: viewkit.SpendOf(s.CostUSD, week),
		Age: Age{Age: shortAge(now.Sub(s.SettledAt)), Stamp: s.SettledAt.UTC().Format(time.RFC3339)},
	}
}

func doneSummary(p reconcile.SettledPage, week spend.Factor) string {
	line := fmt.Sprintf("%d merged", p.Merged)
	if p.Closed > 0 {
		line += fmt.Sprintf(" · %d closed without merging", p.Closed)
	}
	median := "–"
	if d, ok := p.MedianLaunchToMerge.Get(); ok {
		median = clockSpan(d)
	}
	return fmt.Sprintf("%s · %s · median %s launch to merge", line, viewkit.SpendOf(p.CostUSD, week).Line(), median)
}

func doneRangeTabs(params Params) []viewkit.ScopeTab {
	tabs := make([]viewkit.ScopeTab, len(doneRanges))
	for i, d := range doneRanges {
		tabs[i] = viewkit.ScopeTab{
			Label: d.Label, Current: params.Range.effective() == d.Range,
			Path: params.donePath(func(p *Params) { p.Range, p.Page = d.Range, 0 }),
		}
	}
	return tabs
}

func doneFeatureTabs(params Params, feature string, features []string) []viewkit.ScopeTab {
	tabs := []viewkit.ScopeTab{{
		Label: "All features", Current: feature == "",
		Path: params.donePath(func(p *Params) { p.Feature, p.Page = "", 0 }),
	}}
	for _, name := range features {
		tabs = append(tabs, viewkit.ScopeTab{
			Label: featureTitle(Row{Feature: name}), Current: feature == name,
			Path: params.donePath(func(p *Params) { p.Feature, p.Page = name, 0 }),
		})
	}
	return tabs
}

func donePager(params Params, page, total int) Pager {
	if total == 0 {
		return Pager{}
	}
	from := (page-1)*donePageSize + 1
	to := min(page*donePageSize, total)
	pager := Pager{Line: fmt.Sprintf("%d–%d of %d", from, to, total)}
	if page > 1 {
		pager.Newer = params.donePath(func(p *Params) { p.Page = page - 1 })
	}
	if to < total {
		pager.Older = params.donePath(func(p *Params) { p.Page = page + 1 })
	}
	return pager
}

func doneEmpty(params Params) option.Option[viewkit.EmptyState] {
	chips := []viewkit.FilterChip{}
	add := func(label string, clear func(*Params)) {
		chips = append(chips, viewkit.FilterChip{Label: label, Path: params.donePath(clear)})
	}
	if params.Project != "" {
		add("Project: "+params.Project, func(p *Params) { p.Project, p.Repo, p.Feature = "", "", "" })
	}
	if params.Repo != "" {
		add("Repo: "+params.Repo, func(p *Params) { p.Repo = "" })
	}
	if params.Feature != "" {
		add("Feature: "+featureTitle(Row{Feature: params.Feature}), func(p *Params) { p.Feature = "" })
	}
	if params.Range.effective() != DoneRangeAll {
		spec, _ := specOf(params.Range.effective())
		add("Settled within "+spec.Label, func(p *Params) { p.Range = DoneRangeAll })
	}
	if params.Q != "" {
		add("“"+params.Q+"”", func(p *Params) { p.Q = "" })
	}
	clearPath := params.donePath(func(p *Params) { p.Feature, p.Q, p.Range, p.Page = "", "", DoneRangeAll, 0 })
	filters := "filter"
	if len(chips) > 1 {
		filters = "filters"
	}
	return option.Some(viewkit.EmptyState{
		Kind:    viewkit.EmptyFiltered,
		Title:   "No done tickets match",
		Body:    fmt.Sprintf("Nothing settled matches all %d %s. Remove one, or clear them.", len(chips), filters),
		Actions: []viewkit.EmptyAction{{Label: "Clear filters", Path: clearPath, Key: "Esc"}},
		Keys:    []viewkit.KeyHint{},
		Chips:   chips,
		Clear:   clearPath,
	})
}

func caughtUpConsole(params Params, latest reconcile.SettledTicket, total int, now time.Time) viewkit.EmptyState {
	return viewkit.EmptyState{
		Kind:  viewkit.EmptyCaughtUp,
		Title: "No open tickets",
		Body: fmt.Sprintf("All %s settled; the last one %s ago.",
			counted(total, "ticket has", "tickets have"), shortAge(now.Sub(latest.SettledAt))),
		Actions: []viewkit.EmptyAction{
			{Label: "Launch a feature", Path: launchPath, Key: "C", Primary: true},
			{Label: fmt.Sprintf("Show %d done", total), Path: params.doneTabPath()},
		},
		Chips: []viewkit.FilterChip{},
		Keys: []viewkit.KeyHint{
			{Label: "Show ready features", Keys: []string{"C"}},
			{Label: "Search", Keys: []string{"⌘", "K"}},
		},
	}
}

func doneLink(params Params, latest reconcile.SettledTicket, total int, now time.Time) DoneLink {
	return DoneLink{
		Title: counted(total, "done ticket", "done tickets"),
		Meta:  fmt.Sprintf("Last settled %s ago · %s", shortAge(now.Sub(latest.SettledAt)), latest.Title),
		Path:  params.doneTabPath(),
	}
}

type settledScope struct {
	repos   []string
	none    bool
	feature string
}

func (r *Reader) settled(
	ctx context.Context, sc settledScope, q reconcile.SettledQuery,
) (reconcile.SettledPage, error) {
	if sc.none {
		return reconcile.SettledPage{}, nil
	}
	q.Repos, q.Feature = sc.repos, sc.feature
	page, err := r.reconcile.SettledTickets(ctx, q)
	if err != nil {
		return reconcile.SettledPage{}, fmt.Errorf("load settled tickets: %w", err)
	}
	return page, nil
}

type doneView struct {
	tab   option.Option[DoneTab]
	link  option.Option[DoneLink]
	empty option.Option[viewkit.EmptyState]
	total int
}

func settledScopeOf(f frame) settledScope {
	switch {
	case f.params.Repo != "":
		return settledScope{repos: []string{f.params.Repo}}
	case f.project.Name != "":
		return settledScope{repos: f.project.Repos, none: len(f.project.Repos) == 0}
	}
	return settledScope{}
}

func (r *Reader) doneView(
	ctx context.Context, f frame, rawFeature string, openRows int, launch option.Option[viewkit.EmptyState],
) (doneView, error) {
	params := f.params
	sc := settledScopeOf(f)
	sc.feature = params.Feature
	dv := doneView{tab: option.None[DoneTab](), link: option.None[DoneLink](), empty: launch}
	onDone := params.Filter == SectionDone && len(f.repos) > 0
	var features []string
	if onDone && !sc.none {
		var err error
		if features, err = r.reconcile.SettledFeatures(ctx, sc.repos); err != nil {
			return doneView{}, fmt.Errorf("load settled features: %w", err)
		}
		if sc.feature == "" && slices.Contains(features, rawFeature) {
			sc.feature = rawFeature
		}
	}
	latest, err := r.settled(ctx, sc, reconcile.SettledQuery{Limit: 1})
	if err != nil {
		return doneView{}, err
	}
	dv.total = latest.Total
	switch {
	case onDone:
		tab, empty, err := r.doneTab(ctx, f.now, f.week, params, sc, features)
		if err != nil {
			return doneView{}, err
		}
		dv.tab, dv.empty = option.Some(tab), empty
	case latest.Total == 0:
	case launch.IsSome() && len(f.repos) > 0 || launch.IsNone() && params.Filter == SectionUnknown && openRows == 0:
		dv.empty = option.Some(caughtUpConsole(params, latest.Tickets[0], latest.Total, f.now))
	case launch.IsNone() && params.Filter == SectionUnknown:
		dv.link = option.Some(doneLink(params, latest.Tickets[0], latest.Total, f.now))
	}
	return dv, nil
}

func (r *Reader) doneTab(
	ctx context.Context, now time.Time, week spend.Factor, params Params, sc settledScope, features []string,
) (DoneTab, option.Option[viewkit.EmptyState], error) {
	params.Feature = sc.feature
	query := reconcile.SettledQuery{Since: params.Range.since(now), Search: params.Q, Limit: donePageSize}
	page := params.page()
	query.Offset = (page - 1) * donePageSize
	got, err := r.settled(ctx, sc, query)
	if err != nil {
		return DoneTab{}, option.None[viewkit.EmptyState](), err
	}
	if len(got.Tickets) == 0 && got.Total > 0 {
		page = (got.Total + donePageSize - 1) / donePageSize
		query.Offset = (page - 1) * donePageSize
		if got, err = r.settled(ctx, sc, query); err != nil {
			return DoneTab{}, option.None[viewkit.EmptyState](), err
		}
	}
	tab := DoneTab{
		Summary:  doneSummary(got, week),
		Rows:     make([]LedgerRow, len(got.Tickets)),
		Ranges:   doneRangeTabs(params),
		Features: doneFeatureTabs(params, sc.feature, features),
		Pager:    donePager(params, page, got.Total),
	}
	for i, s := range got.Tickets {
		tab.Rows[i] = ledgerRow(s, params, now, week)
	}
	if len(tab.Rows) > 0 {
		return tab, option.None[viewkit.EmptyState](), nil
	}
	return tab, doneEmpty(params), nil
}
