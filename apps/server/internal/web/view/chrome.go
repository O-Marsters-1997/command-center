package view

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type Chrome struct {
	Running      int                        `json:"-"`
	Observe      Age                        `json:"observe"`
	ObserveStale bool                       `json:"observe_stale"`
	LastError    option.Option[TickError]   `json:"last_error"`
	Limits       []Limit                    `json:"limits"`
	SpendPaused  option.Option[SpendPaused] `json:"spend_paused"`
	RefusedRepos []RefusedRepo              `json:"refused_repos"`
	OpenTickets  int                        `json:"open_tickets"`
	PageTitle    string                     `json:"page_title"`
	Home         bool                       `json:"home"`
	Keymap       []KeyGroup                 `json:"-"`
	Crumbs       []Crumb                    `json:"crumbs"`
	RepoScope    string                     `json:"repo_scope"`
	FeatureScope string                     `json:"feature_scope"`
	ProjectScope string                     `json:"project_scope"`
	Nav          []NavItem                  `json:"nav"`
	Tray         Tray                       `json:"tray"`
	LaunchInPage bool                       `json:"launch_in_page"`
}

type Home struct {
	Chrome   `tstype:",extends"`
	Sub      string                            `json:"sub"`
	Counts   HomeCounts                        `json:"counts"`
	Needs    []InboxItem                       `json:"needs"`
	Running  []RunningItem                     `json:"running"`
	Next     []NextItem                        `json:"next"`
	Usage    Usage                             `json:"usage"`
	Features []FeatureProgress                 `json:"features"`
	Merged   []MergedItem                      `json:"merged"`
	Recap    option.Option[Recap]              `json:"recap"`
	Console  option.Option[viewkit.EmptyState] `json:"console"`
	Empty    HomeEmpty                         `json:"empty"`
}

const (
	keyHome     = "g h"
	keyFactory  = "g f"
	keyTickets  = "g t"
	keyInsights = "g i"
	keyRepos    = "g r"
	keyActivity = "g a"
	keySettings = "g s"
	keyKeys     = "?"

	appTitle    = "Command Centre"
	allProjects = "All projects"
)

type Crumb struct {
	Label   string                             `json:"label"`
	Path    string                             `json:"path"`
	Project option.Option[viewkit.ProjectMark] `json:"project"`
	Mono    bool                               `json:"mono"`
}

func projectCrumb(m viewkit.ProjectMark) Crumb {
	return Crumb{Label: m.Name, Path: withQuery(ticketsPath, Params{Project: m.Name}.Query()), Project: option.Some(m)}
}

func featureCrumbs(rows []Row, feature string) []Crumb {
	var crumbs []Crumb
	if i := slices.IndexFunc(rows, func(r Row) bool { return r.Project != "" }); i >= 0 {
		crumbs = append(crumbs, projectCrumb(rows[i].Mark()))
	}
	return append(crumbs, Crumb{Label: feature})
}

type NavItem struct {
	Label   string `json:"label"`
	Path    string `json:"path"`
	Key     string `json:"key"`
	Icon    string `json:"icon"`
	Badge   string `json:"badge"`
	Warn    bool   `json:"warn"`
	Current bool   `json:"current"`
}

func (c *Chrome) setCurrent(key string) {
	for i := range c.Nav {
		c.Nav[i].Current = c.Nav[i].Key == key
	}
}

func (c *Chrome) badge(key, text string, warn bool) {
	for i := range c.Nav {
		if c.Nav[i].Key == key {
			c.Nav[i].Badge, c.Nav[i].Warn = text, warn
		}
	}
}

func (c *Chrome) titled(page string) { c.PageTitle = page + " · " + appTitle }

type Age struct {
	Age   string `json:"-"`
	Stamp string `json:"stamp"`
}

type RefusedRepo struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
	Path   string `json:"path"`
}

type TickError struct {
	Age     Age    `json:"age"`
	Message string `json:"message"`
}

const staleReadingAge = time.Hour

type Limit struct {
	Label string `json:"label"`
	Pct   int    `json:"pct"`
	Value string `json:"value"`
	Reset string `json:"reset"`
	Warn  bool   `json:"warn"`
}

const limitWarnPct = 80

func deriveLimits(spent usage.Spend, now time.Time) []Limit {
	return []Limit{
		limitOf(deriveGauge("five-hour", spend.FiveHour, spent, now), now),
		limitOf(deriveGauge("weekly", spend.SevenDay, spent, now), now),
	}
}

func limitOf(g viewkit.Gauge, now time.Time) Limit {
	l := Limit{
		Label: strings.ToUpper(g.Label[:1]) + g.Label[1:],
		Pct:   g.Pct,
		Value: fmt.Sprintf("%d%%", g.Pct),
		Warn:  g.Pct >= limitWarnPct,
	}
	switch {
	case g.NoReading:
		l.Value, l.Warn = "no reading", false
	case g.Stale:
		l.Value += " · " + g.ReadAgo
	}
	if !g.ResetsAt.IsZero() {
		l.Reset = resetText(now, g.ResetsAt)
	}
	return l
}

func resetText(now, at time.Time) string {
	d := at.Sub(now).Round(time.Minute)
	switch {
	case d <= 0:
		return "Resetting now"
	case d >= 24*time.Hour:
		return fmt.Sprintf("Resets in %dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	}
	return fmt.Sprintf("Resets in %dh %02dm", int(d.Hours()), int(d.Minutes())%60)
}

func deriveGauges(spent usage.Spend, week spend.Factor, now time.Time) []viewkit.Gauge {
	fiveHour := spend.FactorFor(spend.FiveHour, spent.Fits[spend.FiveHour], option.None[spend.Plan]())
	return []viewkit.Gauge{
		withShare(deriveGauge("five-hour", spend.FiveHour, spent, now), fiveHour, spent.CCUSD[spend.FiveHour]),
		withShare(deriveGauge("weekly", spend.SevenDay, spent, now), week, spent.CCUSD[spend.SevenDay]),
	}
}

func withShare(g viewkit.Gauge, f spend.Factor, ccUSD float64) viewkit.Gauge {
	g.CCPct = spend.Share(g.Pct, f, ccUSD)
	g.Calibrating, g.Estimated = !f.Known(), f.Basis == spend.Estimated
	return g
}

func deriveGauge(label string, window spend.Window, spent usage.Spend, now time.Time) viewkit.Gauge {
	reading, ok := spent.Readings[window]
	gauge := viewkit.Gauge{Label: label, Pct: spend.Pct(reading.Utilization), ResetsAt: reading.ResetsAt, NoReading: !ok}
	if age := now.Sub(reading.At); ok && age > staleReadingAge {
		gauge.Stale, gauge.ReadAgo, gauge.ReadAt = true, "read "+shortAge(age)+" ago", reading.At
	}
	return gauge
}

type SpendPaused struct {
	Pct   int `json:"pct"`
	Limit int `json:"limit"`
}
