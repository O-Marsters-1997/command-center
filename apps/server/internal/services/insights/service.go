package insights

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type Store interface {
	MergedTicketFacts(ctx context.Context, q store.Query) ([]derive.TicketFact, error)
	TicketFacts(ctx context.Context, ticketURL string) (derive.TicketFacts, error)
	ConflictFacts(ctx context.Context, q store.Query) (derive.ConflictFacts, error)
	ReworkFacts(ctx context.Context, q store.Query) (derive.ReworkFacts, error)
	DailySpend(ctx context.Context, q store.Query) ([]derive.SpendDay, error)
	StepFacts(ctx context.Context, q store.Query) ([]derive.StepRunFact, []derive.StepParkFact, error)
}

type Clock interface{ Now() time.Time }

type Scope struct {
	Repo     string
	Feature  string
	Repos    []viewkit.ScopeTab
	Features []string
	Stages   []string
	Rollups  map[string][]string
	Week     spend.Factor
	Limits   []viewkit.Gauge
	StageOf  map[string]derive.Stage // reconcile state name to lifecycle stage
}

type Scoper interface {
	Scope(ctx context.Context, now time.Time, repo, feature string) (Scope, error)
}

type Service struct {
	store Store
	clock Clock
}

func NewService(store Store, clock Clock) *Service {
	return &Service{store: store, clock: clock}
}

func localNow(c Clock) time.Time { return c.Now().In(time.Local) }

type costData struct {
	params  Params
	loc     *time.Location
	current derive.Window
	facts   []derive.TicketFact
	prior   []derive.TicketFact
	cost    derive.Cost
	rework  derive.Rework
}

func (s *Service) costData(ctx context.Context, sc Scope, p Params) (costData, error) {
	p.Repo, p.Feature = sc.Repo, sc.Feature
	now := localNow(s.clock)
	loc, err := time.LoadLocation(ianaName(now.Location()))
	if err != nil {
		return costData{}, fmt.Errorf("load timezone: %w", err)
	}
	current, prior := derive.Windows(p.Range, now)
	currentFacts, err := s.store.MergedTicketFacts(ctx, query(p, loc, current, 0))
	if err != nil {
		return costData{}, fmt.Errorf("load merged ticket facts: %w", err)
	}
	priorFacts, err := s.store.MergedTicketFacts(ctx, query(p, loc, prior, -1))
	if err != nil {
		return costData{}, fmt.Errorf("load prior merged ticket facts: %w", err)
	}
	return costData{
		params: p, loc: loc, current: current, facts: currentFacts, prior: priorFacts,
		cost:   derive.DeriveCost(currentFacts, priorFacts, p.Range, p.Metric, sc.Week),
		rework: derive.DeriveRework(currentFacts, priorFacts, p.Range, p.Rework),
	}, nil
}

func (s *Service) Page(ctx context.Context, sc Scope, p Params) (Page, error) {
	c, err := s.costData(ctx, sc, p)
	if err != nil {
		return Page{}, err
	}
	p, cost := c.params, c.cost
	q := query(p, c.loc, c.current, 0)
	conflicts, err := s.store.ConflictFacts(ctx, q)
	if err != nil {
		return Page{}, fmt.Errorf("load conflict facts: %w", err)
	}
	reworkFacts, err := s.store.ReworkFacts(ctx, q)
	if err != nil {
		return Page{}, fmt.Errorf("load rework facts: %w", err)
	}

	stepRuns, stepParks, err := s.store.StepFacts(ctx, q)
	if err != nil {
		return Page{}, fmt.Errorf("load step facts: %w", err)
	}

	repos := make([]viewkit.ScopeTab, len(sc.Repos))
	for i, repo := range sc.Repos {
		repo.Current = repo.Label == p.Repo
		repos[i] = repo
	}
	var features []viewkit.ScopeTab
	for _, feature := range sc.Features {
		features = append(features, viewkit.ScopeTab{Label: feature, Current: feature == p.Feature})
	}
	tabs := make([]viewkit.ScopeTab, len(ranges))
	for i, rng := range ranges {
		label := string(rng)
		if rng == derive.RangeAll {
			label = "All time"
		}
		tabs[i] = viewkit.ScopeTab{
			Label: label, Current: rng == p.Range,
			Path: p.path(pagePath, func(n *Params) { n.Range = rng }),
		}
	}
	stages := derive.DeriveStages(c.facts, sc.Stages, p.Repo != "")
	flow := StageRows(stages.Share)
	reworkView := buildReworkTiles(p, c.rework)
	return Page{
		Empty:  emptyConsole(p, len(c.facts)),
		Params: p, Scope: scopeLine(p, cost, len(repos)),
		KPIs:  buildKPIs(p, derive.DeriveTotals(c.facts), derive.DeriveTotals(c.prior), cost, reworkView),
		Repos: repos, Features: features, Ranges: tabs, Views: viewTabs(p),
		Tiles: buildTiles(p, cost, sc.Week), Cost: cost, Limits: limitsWithReset(sc.Limits, localNow(s.clock)),
		Merged:   mergedViews(derive.MergedTickets(c.facts), sc.Week),
		ChartSrc: p.path(chartPath, func(*Params) {}),
		SpendSrc: p.path(spendPath, func(*Params) {}), Copy: pageCopy,
		Hotspots: hotspotViews(derive.Hotspots(conflicts.Conflicts)), Pairs: pairViews(derive.StackPairs(conflicts)),
		Rework: c.rework, ReworkSrc: p.path(reworkPath, func(*Params) {}),
		ReworkView:  reworkView,
		Parks:       parkViews(derive.ParkLedger(reworkFacts.Parks)),
		Jobs:        jobViews(derive.JobLedger(reworkFacts, sc.Rollups)),
		Stages:      stages,
		StageFlow:   flow,
		StageRanked: stageRanked(flow),
		StageBars:   stageBars(stages.Bars),
		StageBarsBy: stageBarsBy(p),
		StageSource: stageSource(stages.Source),
		Skills:      skillViews(stages.Skills),
		Bands:       bandViews(c.rework.Columns),
		Workflows:   stepViews(derive.DeriveStepStats(stepRuns, stepParks), sc.Week),
	}, nil
}

var metricUnits = map[derive.Metric]string{
	derive.MetricSpend:  "usd",
	derive.MetricTokens: "tokens",
	derive.MetricPct:    "pct",
	derive.MetricWall:   "seconds",
	derive.MetricTools:  "calls",
}

func (s *Service) CostChart(ctx context.Context, sc Scope, p Params) (ChartWire, error) {
	c, err := s.costData(ctx, sc, p)
	if err != nil {
		return ChartWire{}, err
	}
	wire := ChartWire{
		Unit: metricUnits[c.params.Metric], View: c.params.View,
		Dots: []DotWire{}, Buckets: []BucketWire{}, RangeMedian: c.cost.RangeMedian,
	}
	for _, d := range c.cost.Dots {
		href := viewkit.SessionPath(d.Ticket)
		if href != "" {
			href += "?log=insights"
		}
		wire.Dots = append(wire.Dots, DotWire{
			Ticket: ticketName(d.Ticket), Title: d.Title, Href: href,
			MergedAt: d.MergedAt.UTC().Format(time.RFC3339), Value: d.Value, Rolling: d.Rolling,
		})
	}
	for _, b := range c.cost.Buckets {
		wire.Buckets = append(wire.Buckets, BucketWire{Start: b.Start.UTC().Format(time.RFC3339), Median: b.Median, N: b.N})
	}
	return wire, nil
}

func (s *Service) SpendChart(ctx context.Context, sc Scope, p Params) (SpendWire, error) {
	p.Repo, p.Feature = sc.Repo, sc.Feature
	loc, err := time.LoadLocation(ianaName(localNow(s.clock).Location()))
	if err != nil {
		return SpendWire{}, fmt.Errorf("load timezone: %w", err)
	}
	current, _ := derive.Windows(p.Range, localNow(s.clock))
	q := query(p, loc, current, 0)
	days, err := s.store.DailySpend(ctx, q)
	if err != nil {
		return SpendWire{}, fmt.Errorf("load daily spend: %w", err)
	}
	first := q.Until.AddDate(0, 0, 1-int(current.Until.Sub(current.Since).Hours()/24))
	if p.Range == derive.RangeAll {
		first = q.Until
		if len(days) > 0 {
			first = days[0].Day
		}
	}
	metric := derive.MetricSpend
	if sc.Week.Known() {
		metric = derive.MetricPct
	}
	wire := SpendWire{Unit: metricUnits[metric], Days: []SpendDayWire{}}
	for _, d := range derive.SpendSeries(days, first, q.Until) {
		day := SpendDayWire{Start: d.Day.UTC().Format(time.RFC3339), Value: d.USD, USD: d.USD}
		if metric == derive.MetricPct {
			day.Value = spend.PctWeek(d.USD, sc.Week.Value)
		}
		wire.Days = append(wire.Days, day)
	}
	return wire, nil
}

func (s *Service) ReworkChart(ctx context.Context, sc Scope, p Params) (ReworkWire, error) {
	c, err := s.costData(ctx, sc, p)
	if err != nil {
		return ReworkWire{}, err
	}
	wire := ReworkWire{Metric: c.params.Rework, Weeks: []ReworkWeekWire{}, Histogram: []BucketWire{}}
	for _, w := range c.rework.Weeks {
		wire.Weeks = append(wire.Weeks, ReworkWeekWire{Start: w.Start.UTC().Format(time.RFC3339), Hit: w.Hit, Miss: w.Miss})
	}
	for _, b := range c.rework.Histogram {
		start := b.Start.UTC().Format(time.RFC3339)
		wire.Histogram = append(wire.Histogram, BucketWire{Start: start, Median: b.Median * 100, N: b.N})
	}
	return wire, nil
}

func query(p Params, loc *time.Location, w derive.Window, endShiftDays int) store.Query {
	return store.Query{
		Repo: p.Repo, Feature: p.Feature, Loc: loc,
		Since: utcMidnightOfDate(w.Since.In(loc)), Until: utcMidnightOfDate(w.Until.In(loc)).AddDate(0, 0, endShiftDays),
	}
}

func utcMidnightOfDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func ianaName(loc *time.Location) string {
	if name := loc.String(); name != "Local" {
		return name
	}
	if name := systemTimezoneName(); name != "" {
		return name
	}
	return "UTC"
}

func systemTimezoneName() string {
	target, err := os.Readlink("/etc/localtime")
	if err != nil {
		return ""
	}
	const zoneinfoDir = "zoneinfo/"
	i := strings.Index(target, zoneinfoDir)
	if i < 0 {
		return ""
	}
	return target[i+len(zoneinfoDir):]
}
