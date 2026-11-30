package view

import (
	"slices"
	"strconv"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	"github.com/O-Marsters-1997/command-center/internal/plan/spend"
	"github.com/O-Marsters-1997/command-center/internal/store"
)

type Chrome struct {
	Running        int                        `json:"running"`
	Observe        Age                        `json:"observe"`
	ObserveStale   bool                       `json:"observe_stale"`
	LastError      option.Option[TickError]   `json:"last_error"`
	Gauges         []Gauge                    `json:"gauges"`
	SpendPaused    option.Option[SpendPaused] `json:"spend_paused"`
	RefusedRepos   []RefusedRepo              `json:"refused_repos"`
	OpenTickets    int                        `json:"open_tickets"`
	PageTitle      string                     `json:"page_title"`
	Home           bool                       `json:"home"`
	Keymap         []KeyGroup                 `json:"-"`
	Crumbs         []Crumb                    `json:"crumbs"`
	RepoScope      string                     `json:"repo_scope"`
	FeatureScope   string                     `json:"feature_scope"`
	ProjectScope   string                     `json:"project_scope"`
	ProjectHue     int                        `json:"project_hue"`
	ProjectInitial string                     `json:"project_initial"`
	ScopeMenu      []ScopeChoice              `json:"scope_menu"`
	Launch         NavItem                    `json:"launch_nav"`
	Nav            []NavItem                  `json:"nav"`
	Sidebar        Sidebar                    `json:"-"`
	Tray           Tray                       `json:"tray"`
}

type Sidebar struct {
	Width     int  `json:"width"`
	Collapsed bool `json:"collapsed"`
}

const (
	sidebarMin     = 220
	sidebarMax     = 440
	sidebarInitial = 300
)

func (Sidebar) Min() int { return sidebarMin }
func (Sidebar) Max() int { return sidebarMax }

func ParseSidebar(width, collapsed string) Sidebar {
	w, err := strconv.Atoi(width)
	if err != nil {
		w = sidebarInitial
	}
	return Sidebar{Width: min(max(w, sidebarMin), sidebarMax), Collapsed: collapsed == "1"}
}

const (
	keyFactory  = "g f"
	keyTickets  = "g t"
	keyInsights = "g i"
	keyRepos    = "g r"
	keyLaunch   = "c"

	appTitle = "Command Centre"
)

type Crumb struct {
	Label   string                     `json:"label"`
	Path    string                     `json:"path"`
	Project option.Option[ProjectMark] `json:"project"`
	Mono    bool                       `json:"mono"`
}

func projectCrumb(m ProjectMark) Crumb {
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
	c.Launch.Current = c.Launch.Key == key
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

func (c *Chrome) scopeToProject(p store.Project) {
	c.ProjectScope, c.ProjectHue = p.Name, p.Hue
	c.ProjectInitial = initial(p.Name)
}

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

type Gauge struct {
	Label       string    `json:"label"`
	Pct         int       `json:"pct"`
	Calibrating bool      `json:"calibrating"`
	CCPct       int       `json:"cc_pct"`
	ResetsAt    time.Time `json:"resets_at"`
	ResetsIn    string    `json:"-"`
	NoReading   bool      `json:"no_reading"`
	Stale       bool      `json:"stale"`
	ReadAt      time.Time `json:"read_at"`
	ReadAgo     string    `json:"-"`
}

const staleReadingAge = time.Hour

type windowSplit struct {
	Fit   spend.Result
	CCUSD float64
}

func deriveGauges(
	gauges map[agentlog.Window]store.Gauge, split map[agentlog.Window]windowSplit, now time.Time,
) []Gauge {
	return []Gauge{
		deriveGauge("five-hour", agentlog.FiveHour, gauges, split, now),
		deriveGauge("weekly", agentlog.SevenDay, gauges, split, now),
	}
}

func deriveGauge(
	label string, window agentlog.Window, gauges map[agentlog.Window]store.Gauge, split map[agentlog.Window]windowSplit,
	now time.Time,
) Gauge {
	reading, ok := gauges[window]
	gauge := Gauge{Label: label, Pct: spend.Pct(reading.Utilization), ResetsAt: reading.ResetsAt, NoReading: !ok}
	if age := now.Sub(reading.At); ok && age > staleReadingAge {
		gauge.Stale, gauge.ReadAgo, gauge.ReadAt = true, "read "+shortAge(age)+" ago", reading.At
	}
	w := split[window]
	gauge.CCPct, gauge.Calibrating = spend.Share(gauge.Pct, w.Fit, w.CCUSD)
	return gauge
}

type SpendPaused struct {
	Pct   int `json:"pct"`
	Limit int `json:"limit"`
}
