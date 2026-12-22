package insights

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	sparkWidth     = 72.0
	sparkHeight    = 28.0
	sparkMinPoints = 2
	stageRampSteps = 6
)

type Page struct {
	Params   Params             `json:"params"`
	Scope    string             `json:"scope"`
	Repos    []viewkit.ScopeTab `json:"repos"`
	Features []viewkit.ScopeTab `json:"features"`
	Ranges   []viewkit.ScopeTab `json:"ranges"`
	Views    []viewkit.ScopeTab `json:"views"`
	Tiles    []TileView         `json:"tiles"`
	Merged   []MergedView       `json:"merged"`
	Cost     derive.Cost        `json:"cost"`
	Limits   []viewkit.Gauge    `json:"limits"`
	ChartSrc string             `json:"chart_src"`
	SpendSrc string             `json:"spend_src"`
	Copy     Copy               `json:"copy"`
	KPIs     []KPIView          `json:"kpis"`
	Hotspots []HotspotView      `json:"hotspots"`
	Pairs    []PairView         `json:"pairs"`

	Rework     derive.Rework `json:"rework"`
	ReworkSrc  string        `json:"rework_src"`
	ReworkView []TileView    `json:"rework_view"`
	Parks      []ParkView    `json:"parks"`
	Jobs       []JobView     `json:"jobs"`
	Stages     derive.Stages `json:"stages"`

	StageFlow   []StageRow     `json:"stage_flow"`
	StageRanked []StageRow     `json:"stage_ranked"`
	StageBars   []StageBarView `json:"stage_bars"`
	StageBarsBy string         `json:"stage_bars_by"`
	StageSource string         `json:"stage_source"`
	Skills      []SkillView    `json:"skills"`
	Bands       []BandView     `json:"bands"`
	Workflows   []StepView     `json:"workflows"`

	Empty option.Option[viewkit.EmptyState] `json:"empty"`
}

func emptyConsole(p Params, facts int) option.Option[viewkit.EmptyState] {
	if facts > 0 {
		return option.None[viewkit.EmptyState]()
	}
	chips := []viewkit.FilterChip{}
	add := func(label string, drop func(*Params)) {
		chips = append(chips, viewkit.FilterChip{Label: label, Path: p.path(pagePath, drop)})
	}
	if p.Repo != "" {
		add("Repo: "+p.Repo, func(n *Params) { n.Repo = "" })
	}
	if p.Feature != "" {
		add("Feature: "+p.Feature, func(n *Params) { n.Feature = "" })
	}
	if p.Range != derive.RangeAll {
		add("Range: "+string(p.Range), func(n *Params) { n.Range = derive.RangeAll })
	}
	if len(chips) > 0 {
		clearPath := p.path(pagePath, func(n *Params) { n.Repo, n.Feature, n.Range = "", "", derive.RangeAll })
		return option.Some(viewkit.FilteredEmpty("No merged tickets match", "Nothing merged", clearPath, chips))
	}
	return option.Some(viewkit.EmptyState{
		Kind:  viewkit.EmptyFirstRun,
		Title: "Nothing merged yet",
		Body: "Insights read the runs of tickets that have merged: cost, rework, conflicts and where the " +
			"tokens go. Merge a first ticket and they fill in.",
		Actions: []viewkit.EmptyAction{{Label: "Open the factory", Path: "/factory", Key: "G", Primary: true}},
		Chips:   chips,
		Keys:    []viewkit.KeyHint{},
	})
}

type MergedView struct {
	Ticket   string        `json:"ticket"`
	Title    string        `json:"title"`
	Href     string        `json:"href"`
	Feature  string        `json:"feature"`
	MergedAt string        `json:"merged_at"`
	Spend    viewkit.Spend `json:"spend"`
	Tokens   string        `json:"tokens"`
	Wall     string        `json:"wall"`
	Pushes   int           `json:"pushes"`
}

func mergedViews(rows []derive.MergedTicket, week spend.Factor) []MergedView {
	views := make([]MergedView, len(rows))
	for i, r := range rows {
		views[i] = MergedView{
			Ticket: ticketName(r.Ticket), Title: r.Title, Href: viewkit.SessionPath(r.Ticket), Feature: r.Feature,
			MergedAt: r.MergedAt.UTC().Format(time.RFC3339),
			Spend:    viewkit.SpendOf(r.SpendUSD, week),
			Tokens:   FormatMetric(derive.MetricTokens, float64(r.Tokens)),
			Wall:     FormatMetric(derive.MetricWall, r.Wall.Seconds()),
			Pushes:   r.Pushes,
		}
	}
	return views
}

var viewLabels = []struct {
	view  derive.View
	label string
}{{derive.ViewTicket, "Each ticket"}, {derive.ViewWeek, "By week"}}

func viewTabs(p Params) []viewkit.ScopeTab {
	tabs := make([]viewkit.ScopeTab, len(viewLabels))
	for i, v := range viewLabels {
		tabs[i] = viewkit.ScopeTab{
			Label: v.label, Current: v.view == p.View,
			Path: p.path(pagePath, func(n *Params) { n.View = v.view }),
		}
	}
	return tabs
}

type ParkView struct {
	Reason  string `json:"reason"`
	Example string `json:"example"`
	Times   int    `json:"times"`
	Tokens  string `json:"tokens"`
	Share   int    `json:"share"`
}

type StepView struct {
	Workflow    string        `json:"workflow"`
	Revision    int           `json:"revision"`
	Step        string        `json:"step"`
	Runs        int           `json:"runs"`
	PassRate    string        `json:"pass_rate"`
	MeanRounds  string        `json:"mean_rounds"`
	MeanSeconds string        `json:"mean_duration"`
	Spend       viewkit.Spend `json:"spend"`
	ParkRate    string        `json:"park_rate"`
}

func stepViews(stats []derive.StepStats, week spend.Factor) []StepView {
	views := make([]StepView, len(stats))
	for i, s := range stats {
		views[i] = StepView{
			Workflow: s.Workflow, Revision: s.Revision, Step: s.Step, Runs: s.Runs,
			PassRate:    fmt.Sprintf("%.0f%%", s.PassRate*100),
			MeanRounds:  fmt.Sprintf("%.1f", s.MeanRounds),
			MeanSeconds: time.Duration(s.MeanSeconds * float64(time.Second)).Round(time.Second).String(),
			Spend:       viewkit.SpendOf(s.Spend, week),
			ParkRate:    fmt.Sprintf("%.0f%%", s.ParkRate*100),
		}
	}
	return views
}

type JobView struct {
	Name      string `json:"name"`
	Repo      string `json:"repo"`
	Failures  int    `json:"failures"`
	FixTokens string `json:"fix_tokens"`
	Share     int    `json:"share"`
}

type HotspotView struct {
	Path      string `json:"path"`
	Generated bool   `json:"generated"`
	Tickets   int    `json:"tickets"`
	Repeats   int    `json:"repeats"`
	Share     int    `json:"share"`
}

type PairView struct {
	A     string `json:"a"`
	B     string `json:"b"`
	AName string `json:"a_name"`
	BName string `json:"b_name"`
	Path  string `json:"path"`
}

type StageRow struct {
	Label  string `json:"label"`
	Hue    string `json:"hue"`
	Tokens string `json:"tokens"`
	Pct    string `json:"pct"`
	Width  string `json:"width"`
	Top    bool   `json:"top"`
	share  float64
}

type StageBarView struct {
	Label string     `json:"label"`
	Rows  []StageRow `json:"rows"`
}

type SkillView struct {
	Skill   string `json:"skill"`
	Tokens  string `json:"tokens"`
	Pct     string `json:"pct"`
	Tickets int    `json:"tickets"`
	Width   int    `json:"width"`
}

type BandView struct {
	Label  string `json:"label"`
	Glyph  string `json:"glyph"`
	Share  string `json:"share"`
	Tokens string `json:"tokens"`
	Wall   string `json:"wall"`
	Count  int    `json:"count"`
}

type TileView struct {
	derive.Tile `tstype:",extends"`
	Label       string `json:"label"`
	Figure      string `json:"figure"`
	Chip        string `json:"chip"`
	Path        string `json:"path"`
	Spark       string `json:"spark"`
	Current     bool   `json:"current"`
}

type StageTimeView struct {
	Label string `json:"label"`
	Time  string `json:"time"`
	Width string `json:"width"`
}

type StepTimeView struct {
	Step  string        `json:"step"`
	Runs  int           `json:"runs"`
	Time  string        `json:"time"`
	Spend viewkit.Spend `json:"spend"`
	Width string        `json:"width"`
}

type BreakdownView struct {
	Stages       []StageTimeView `json:"stages"`
	Steps        []StepTimeView  `json:"steps"`
	BetweenSteps string          `json:"between_steps"`
	Total        string          `json:"total"`
	Note         string          `json:"note"`
}

const noStageHistory = "No launch or stage history was recorded for this ticket."

func BreakdownViewOf(b derive.Breakdown, week spend.Factor) BreakdownView {
	view := BreakdownView{Stages: []StageTimeView{}, Steps: []StepTimeView{}}
	if b.Tickets == 0 {
		view.Note = noStageHistory
		return view
	}
	var total, building time.Duration
	for _, s := range b.Stages {
		total += s.Time
		if s.Stage.Key == derive.BuildingStageKey {
			building = s.Time
		}
	}
	for _, s := range b.Stages {
		view.Stages = append(view.Stages, StageTimeView{
			Label: s.Stage.Label, Time: wallTime(s.Time), Width: widthOf(s.Time, total),
		})
	}
	for _, s := range b.Steps {
		view.Steps = append(view.Steps, StepTimeView{
			Step: s.Step, Runs: s.Runs, Time: wallTime(s.Time),
			Spend: viewkit.SpendOf(s.SpendUSD, week), Width: widthOf(s.Time, building),
		})
	}
	view.BetweenSteps, view.Total = wallTime(b.BetweenSteps), wallTime(total)
	return view
}

func wallTime(d time.Duration) string { return FormatMetric(derive.MetricWall, d.Seconds()) }

func widthOf(part, whole time.Duration) string {
	if whole == 0 {
		return "0.00"
	}
	return fmt.Sprintf("%.2f", float64(part)/float64(whole)*100)
}

func StageRows(shares []derive.StageShare) []StageRow {
	rows := make([]StageRow, len(shares))
	var topShare float64
	skills := 0
	for i, s := range shares {
		row := StageRow{
			Tokens: FormatMetric(derive.MetricTokens, float64(s.Tokens)),
			Pct:    fmt.Sprintf("%.0f%%", s.Share*100),
			Width:  fmt.Sprintf("%.2f", s.Share*100),
			share:  s.Share,
		}
		switch s.Stage.Kind {
		case derive.StageSetup:
			row.Label, row.Hue = "Setup", "setup"
		case derive.StageSkill:
			skills++
			row.Label, row.Hue = s.Stage.Skill, strconv.Itoa(min(skills, stageRampSteps))
		case derive.StageOtherSkills:
			row.Label, row.Hue = "Other skills", "other"
		case derive.StageFollowUps:
			row.Label, row.Hue = "Follow-ups", "follow-ups"
		case derive.StageResolve:
			row.Label, row.Hue = "Resolve", "resolve"
		}
		rows[i] = row
		topShare = max(topShare, s.Share)
	}
	if topShare > 0 {
		if i := slices.IndexFunc(rows, func(r StageRow) bool { return r.share == topShare }); i >= 0 {
			rows[i].Top = true
		}
	}
	return rows
}

func stageRanked(flow []StageRow) []StageRow {
	rows := slices.Clone(flow)
	slices.SortStableFunc(rows, func(a, b StageRow) int { return cmp.Compare(b.share, a.share) })
	return rows
}

func stageBars(bars []derive.StageBar) []StageBarView {
	views := make([]StageBarView, len(bars))
	for i, b := range bars {
		views[i] = StageBarView{Label: b.Label, Rows: StageRows(b.Shares)}
	}
	return views
}

func stageBarsBy(p Params) string {
	if p.Repo != "" {
		return "By feature"
	}
	return "By repo"
}

func stageSource(src derive.StageSource) string {
	if src == derive.StagesFromConfig {
		return "Stages: insights.stages"
	}
	return "Stages: skills these tickets loaded"
}

func skillViews(skills []derive.SkillRow) []SkillView {
	rows := make([]SkillView, len(skills))
	for i, s := range skills {
		rows[i] = SkillView{
			Skill: s.Skill, Tickets: s.Tickets, Pct: fmt.Sprintf("%.0f%%", s.Share*100),
			Width:  int(s.Share * 100),
			Tokens: FormatMetric(derive.MetricTokens, float64(s.Tokens)),
		}
	}
	return rows
}

func hotspotViews(hotspots []derive.HotspotRow) []HotspotView {
	top := 0
	for _, h := range hotspots {
		top = max(top, h.Tickets)
	}
	rows := make([]HotspotView, len(hotspots))
	for i, h := range hotspots {
		rows[i] = HotspotView{
			Path: h.Path, Generated: h.Generated, Tickets: h.Tickets, Repeats: h.Repeats,
			Share: share(h.Tickets, top),
		}
	}
	return rows
}

func parkViews(parks []derive.ParkRow) []ParkView {
	top := 0
	for _, r := range parks {
		top = max(top, r.Times)
	}
	rows := make([]ParkView, len(parks))
	for i, r := range parks {
		rows[i] = ParkView{
			Reason: r.Reason, Example: r.Example, Times: r.Times, Share: share(r.Times, top),
			Tokens: FormatMetric(derive.MetricTokens, float64(r.Tokens)),
		}
	}
	return rows
}

func jobViews(jobs []derive.JobRow) []JobView {
	top := 0
	for _, r := range jobs {
		top = max(top, r.Failures)
	}
	rows := make([]JobView, len(jobs))
	for i, r := range jobs {
		rows[i] = JobView{
			Name: r.Name, Repo: r.Repo, Failures: r.Failures, Share: share(r.Failures, top),
			FixTokens: FormatMetric(derive.MetricTokens, float64(r.FixTokens)),
		}
	}
	return rows
}

func pairViews(pairs []derive.StackPair) []PairView {
	rows := make([]PairView, len(pairs))
	for i, p := range pairs {
		rows[i] = PairView{A: p.A, B: p.B, AName: ticketName(p.A), BName: ticketName(p.B), Path: p.Path}
	}
	return rows
}

func share(n, top int) int {
	if top == 0 {
		return 0
	}
	return n * 100 / top
}

var bandLooks = map[derive.PushBand]struct{ label, glyph string }{
	derive.BandFirst:     {"First push", "done"},
	derive.BandTwo:       {"Two pushes", "running"},
	derive.BandThreePlus: {"Three or more", "failed"},
}

func bandViews(columns []derive.BandColumn) []BandView {
	bands := make([]BandView, len(columns))
	for i, c := range columns {
		look := bandLooks[c.Band]
		bands[i] = BandView{
			Label: look.label, Glyph: look.glyph, Count: c.Count,
			Share:  fmt.Sprintf("%.0f%%", c.Share*100),
			Tokens: FormatMetric(derive.MetricTokens, float64(c.MedianTokens)),
			Wall:   FormatMetric(derive.MetricWall, c.MedianWall.Seconds()),
		}
	}
	return bands
}

func ticketName(ticket string) string {
	name := ticket[strings.LastIndexByte(ticket, '/')+1:]
	if _, err := strconv.Atoi(name); err == nil {
		return "#" + name
	}
	return name
}

var tileLabels = map[derive.Metric]string{
	derive.MetricSpend:  "Spend",
	derive.MetricTokens: "Tokens",
	derive.MetricPct:    "% of week",
	derive.MetricWall:   "Wall clock",
	derive.MetricTools:  "Tool calls",
}

var reworkLabels = map[derive.ReworkMetric]string{
	derive.ReworkGreen:      "First push green",
	derive.ReworkConflicted: "Refreshes conflicted",
	derive.ReworkPushes:     "Three or more pushes",
}

func buildReworkTiles(p Params, rework derive.Rework) []TileView {
	tiles := make([]TileView, len(rework.Tiles))
	for i, t := range rework.Tiles {
		m := derive.ReworkMetric(t.Metric)
		tv := TileView{
			Tile: t, Label: reworkLabels[m], Figure: "—", Chip: chipText(t),
			Path:    p.path(pagePath, func(n *Params) { n.Rework = m }),
			Current: m == rework.Selected,
		}
		if t.N > 0 {
			tv.Figure = fmt.Sprintf("%.0f%%", t.Median*100)
			tv.Spark = sparkPath(t.Spark)
		}
		tiles[i] = tv
	}
	return tiles
}

func scopeLine(p Params, cost derive.Cost, repos int) string {
	n := 0
	if len(cost.Tiles) > 0 {
		n = cost.Tiles[0].N
	}
	noun := "merged tickets"
	if n == 1 {
		noun = "merged ticket"
	}
	line := fmt.Sprintf("%d %s in %s", n, noun, p.span())
	switch {
	case p.Repo != "":
		return line + " in " + p.Repo
	case repos > 1:
		return fmt.Sprintf("%s across %d repos", line, repos)
	}
	return line
}

func buildTiles(p Params, cost derive.Cost, week spend.Factor) []TileView {
	populated := 0
	for _, b := range cost.Buckets {
		if b.N > 0 {
			populated++
		}
	}
	tiles := make([]TileView, len(cost.Tiles))
	for i, t := range cost.Tiles {
		tv := TileView{
			Tile: t, Label: tileLabels[t.Metric], Figure: "—", Chip: chipText(t),
			Path:    p.path(pagePath, func(n *Params) { n.Metric = t.Metric }),
			Current: t.Metric == cost.Selected,
		}
		switch {
		case t.N == 0:
		case t.Metric == derive.MetricPct && cost.Calibrating:
			tv.Figure = fmt.Sprintf("Calibrating (%d intervals)", week.Samples)
		default:
			tv.Figure = FormatMetric(t.Metric, t.Median)
			if populated >= sparkMinPoints {
				tv.Spark = sparkPath(t.Spark)
			}
		}
		tiles[i] = tv
	}
	return tiles
}

type KPIView struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub"`
}

func buildKPIs(p Params, cur, prior derive.Totals, cost derive.Cost, rework []TileView) []KPIView {
	window := strings.Replace(p.span(), "the last", "the prior", 1)
	if p.Range == derive.RangeAll {
		window = "earlier history"
	}
	kpis := []KPIView{
		{
			Label: "Tokens spent", Value: FormatMetric(derive.MetricTokens, float64(cur.Tokens)),
			Sub: FormatMetric(derive.MetricTokens, float64(prior.Tokens)) + " in " + window,
		},
		{Label: "Merged tickets", Value: strconv.Itoa(cur.Tickets), Sub: fmt.Sprintf("%d in %s", prior.Tickets, window)},
	}
	if i := slices.IndexFunc(cost.Tiles, func(t derive.Tile) bool { return t.Metric == derive.MetricTokens }); i >= 0 {
		t := cost.Tiles[i]
		perTicket := KPIView{Label: "Tokens per merged ticket", Value: "—", Sub: compareLine(chipText(t), window)}
		if t.N > 0 {
			perTicket.Value = FormatMetric(derive.MetricTokens, t.Median)
		}
		kpis = append(kpis, perTicket)
	}
	for _, t := range rework {
		if derive.ReworkMetric(t.Metric) == derive.ReworkGreen {
			kpis = append(kpis, KPIView{Label: "First push green", Value: t.Figure, Sub: compareLine(t.Chip, window)})
		}
	}
	return kpis
}

func compareLine(chip, window string) string {
	if chip == "" {
		return "No merged tickets"
	}
	return chip + " vs " + window
}

func chipText(t derive.Tile) string {
	if t.N == 0 {
		return ""
	}
	change, ok := t.Change.Get()
	if !ok {
		return "n too small"
	}
	arrow := "↗"
	if change.Fraction < 0 {
		arrow = "↘"
	}
	return fmt.Sprintf("%s %+.1f%%", arrow, change.Fraction*100)
}

func FormatMetric(m derive.Metric, v float64) string {
	switch m {
	case derive.MetricTokens:
		switch {
		case v >= 1e6:
			return fmt.Sprintf("%.1fM", v/1e6)
		case v >= 1e3:
			return fmt.Sprintf("%.1fk", v/1e3)
		}
		return fmt.Sprintf("%.0f", v)
	case derive.MetricSpend:
		return fmt.Sprintf("$%.2f", v)
	case derive.MetricPct:
		return fmt.Sprintf("%.1f%%", v)
	case derive.MetricWall:
		d := time.Duration(v * float64(time.Second)).Round(time.Second)
		switch {
		case d >= time.Hour:
			return fmt.Sprintf("%dh %02dm", int(d.Hours()), int(d.Minutes())%60)
		case d >= time.Minute:
			return fmt.Sprintf("%dm", int(d.Minutes()))
		}
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case derive.MetricTools:
	}
	return fmt.Sprintf("%.0f", v)
}

func sparkPath(xs []float64) string {
	if len(xs) < sparkMinPoints {
		return ""
	}
	const pad = 2.0
	lo, hi := slices.Min(xs), slices.Max(xs)
	span := max(hi-lo, 1e-9)
	return polyline(len(xs),
		func(i int) float64 { return float64(i) * sparkWidth / float64(len(xs)-1) },
		func(i int) float64 { return sparkHeight - pad - (xs[i]-lo)/span*(sparkHeight-2*pad) },
	)
}

func polyline(count int, x, y func(i int) float64) string {
	var b strings.Builder
	for i := range count {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&b, "%s %.2f %.2f ", cmd, x(i), y(i))
	}
	return strings.TrimSpace(b.String())
}

func limitsWithReset(gauges []viewkit.Gauge, now time.Time) []viewkit.Gauge {
	limits := slices.Clone(gauges)
	for i := range limits {
		if !limits[i].ResetsAt.IsZero() {
			limits[i].ResetsIn = untilReset(now, limits[i].ResetsAt)
		}
	}
	return limits
}

func untilReset(now, at time.Time) string {
	d := at.Sub(now)
	if d <= 0 {
		return "resetting now"
	}
	d = d.Round(time.Minute)
	if d >= 24*time.Hour {
		return fmt.Sprintf("in %dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	}
	return fmt.Sprintf("in %dh %02dm", int(d.Hours()), int(d.Minutes())%60)
}
