package view

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const ticketsPath = "/tickets"

type Home struct {
	Chrome `tstype:",extends"`
	Target string `json:"target"`
}

func (r *Reader) Home(ctx context.Context, now time.Time) (Home, error) {
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return Home{}, fmt.Errorf("load frame: %w", err)
	}
	chrome := f.chrome
	chrome.Home = true
	home := Home{Chrome: chrome, Target: ticketsPath}
	for _, g := range railFromFrame(f, RailParams{}).Groups {
		if g.Key == RailNeedsYou {
			home.Target = g.Rows[0].Path
		}
	}
	return home, nil
}

type RailGroupKey string

const (
	RailNeedsYou RailGroupKey = "needs_you"
	RailRunning  RailGroupKey = "running"
	RailQueued   RailGroupKey = "queued"
	RailDone     RailGroupKey = "done"
)

type RailGroup struct {
	Key   RailGroupKey `json:"key"`
	Title string       `json:"title"`
	Count string       `json:"count"`
	Open  bool         `json:"open"`
	Rows  []RailRow    `json:"rows"`
}

type RailRow struct {
	URL     string           `json:"url"`
	Path    string           `json:"path"`
	Ref     string           `json:"ref"`
	Title   string           `json:"title"`
	Feature string           `json:"feature"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Trail   string           `json:"trail"`
	Current bool             `json:"current"`
}

type Rail struct {
	Nav       RailNav     `json:"nav"`
	Groups    []RailGroup `json:"groups"`
	Limits    []Limit     `json:"limits"`
	Health    RailHealth  `json:"health"`
	Collapsed bool        `json:"collapsed"`
}

type RailNav struct {
	Items    []NavItem     `json:"items"`
	Foot     []NavItem     `json:"foot"`
	Scope    string        `json:"scope"`
	Running  string        `json:"running"`
	Unscoped bool          `json:"unscoped"`
	Scopes   []ScopeChoice `json:"scopes"`
}

type RailHealth struct {
	Observe Age                      `json:"observe"`
	Stale   bool                     `json:"stale"`
	Error   option.Option[TickError] `json:"error"`
}

type RailParams struct {
	Sel       string `json:"sel"`
	Project   string `json:"project"`
	Repo      string `json:"repo"`
	NavKey    string `json:"nav_key"`
	Collapsed bool   `json:"collapsed"`

	ProjectRepos []string `json:"project_repos"`
}

func RailNavKey(currentURL string) string {
	u, err := url.Parse(currentURL)
	if err != nil {
		return ""
	}
	section, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	switch section {
	case "":
		return keyHome
	case "factory":
		return keyFactory
	case "insights":
		return keyInsights
	case "repos":
		return keyRepos
	case "activity":
		return keyActivity
	case "launch", "build", "dev":
		return ""
	default:
		return keyTickets
	}
}

func RailScope(currentURL string) (project, repo string) {
	u, err := url.Parse(currentURL)
	if err != nil {
		return "", ""
	}
	q := u.Query()
	return q.Get("project"), q.Get("repo")
}

func RailSelection(currentURL string) string {
	u, err := url.Parse(currentURL)
	if err != nil {
		return ""
	}
	if !strings.HasPrefix(u.Path, "/s/") {
		return ""
	}
	return u.Path
}

func (r *Reader) Rail(ctx context.Context, now time.Time, params RailParams) (Rail, error) {
	f, err := r.loadFrame(ctx, now, Params{Repo: params.Repo, Project: params.Project})
	if err != nil {
		return Rail{}, fmt.Errorf("load frame: %w", err)
	}
	return railFromFrame(f, params), nil
}

func railFromFrame(f frame, params RailParams) Rail {
	params.Repo = f.params.Repo
	params.Project, params.ProjectRepos = f.project.Name, f.project.Repos
	return Rail{
		Nav:    railNav(f, params.NavKey),
		Groups: BuildRailGroups(f.rows, f.now, params),
		Limits: nonNil(f.chrome.Limits),
		Health: RailHealth{
			Observe: f.chrome.Observe, Stale: f.chrome.ObserveStale, Error: f.chrome.LastError,
		},
		Collapsed: params.Collapsed,
	}
}

func railNav(f frame, key string) RailNav {
	c := f.chrome
	c.Nav = slices.Clone(c.Nav)
	c.setCurrent(key)
	foot := []NavItem{
		{Label: "Activity", Path: "/activity", Key: keyActivity, Icon: "activity", Current: key == keyActivity},
		{Label: "Shortcuts", Key: keyKeys, Icon: "keys"},
	}
	return RailNav{
		Items: c.Nav, Foot: foot, Running: runningLabel(c.Running), Scopes: nonNil(f.scopes),
		Scope:    cmp.Or(c.ProjectScope, c.RepoScope, allProjects),
		Unscoped: c.ProjectScope == "" && c.RepoScope == "",
	}
}

func scopeRailRows(rows []Row, params RailParams) []Row {
	if params.Repo == "" && params.Project == "" {
		return rows
	}
	groups := FilterGroupsByRepo(groupRows(rows), params.Repo)
	if params.Project != "" {
		groups = FilterGroupsByProject(groups, params.ProjectRepos)
	}
	return rowsIn(groups)
}

var intentWords = map[derive.Verb]struct{ action, running string }{
	derive.VerbKill:           {"Kill", "Killing…"},
	derive.VerbReRun:          {"Re-run", "Re-running…"},
	derive.VerbRetryPush:      {"Retry push", "Retrying push…"},
	derive.VerbRemoveWorktree: {"Remove worktree", "Removing worktree…"},
	derive.VerbCancel:         {"Disarm", "Disarming…"},
	derive.VerbRefresh:        {"Refresh", "Refreshing…"},
	derive.VerbAbort:          {"Abort", "Aborting…"},
	derive.VerbResolve:        {"Resolve conflict", "Resolving…"},
	derive.VerbFollowUp:       {"Follow-up", "Following up…"},
	derive.VerbRaise:          {"Raise", "Raising…"},
	derive.VerbAdoptHead:      {"Adopt head", "Adopting head…"},
}

func intentLabel(st derive.IntentStatus) string {
	words, ok := intentWords[st.Record.Verb]
	if !ok {
		words.action = string(st.Record.Verb)
		words.running = words.action + "…"
	}
	switch {
	case st.Outcome == derive.IntentFailed:
		return words.action + " failed"
	case st.Phase == derive.PhaseRunning:
		return words.running
	}
	return words.action + " queued"
}

var railTitles = map[RailGroupKey]string{
	RailNeedsYou: "Needs you",
	RailRunning:  "Running",
	RailQueued:   "Queued",
	RailDone:     "Done",
}

var railOrder = []RailGroupKey{RailNeedsYou, RailRunning, RailQueued, RailDone}

func railGroupOf(r Row) (RailGroupKey, bool) {
	switch r.Glyph {
	case derive.GlyphFailed, derive.GlyphAttention:
		return RailNeedsYou, true
	case derive.GlyphRunning, derive.GlyphChecking:
		return RailRunning, true
	case derive.GlyphDone:
		return RailDone, r.Worktree != ""
	case derive.GlyphReady, derive.GlyphBlocked, derive.GlyphPending, derive.GlyphUnknown:
		return RailQueued, true
	}
	return RailQueued, true
}

func railCounts(rows []Row) map[RailGroupKey]int {
	counts := map[RailGroupKey]int{}
	for _, r := range rows {
		if key, ok := railGroupOf(r); ok {
			counts[key]++
		}
	}
	return counts
}

func railTrail(r Row, key RailGroupKey, now time.Time) string {
	if r.Intent.IsSome() {
		return intentLabel(r.Intent.Unwrap())
	}
	switch {
	case key == RailNeedsYou:
		if at, err := time.Parse(time.RFC3339, r.Updated.Stamp); err == nil {
			return shortAge(now.Sub(at))
		}
	case key == RailRunning && r.Glyph == derive.GlyphChecking:
		return "Checks"
	case key == RailRunning && r.Alive:
		return shortAge(time.Duration(r.ElapsedSeconds) * time.Second)
	case key == RailQueued && r.Glyph == derive.GlyphReady:
		return "Ready"
	case key == RailQueued && r.Glyph == derive.GlyphBlocked:
		return "Blocked"
	case key == RailQueued:
		return r.Label
	case key == RailDone:
		return r.Ticket()
	}
	return ""
}

func BuildRailGroups(rows []Row, now time.Time, params RailParams) []RailGroup {
	rows = scopeRailRows(rows, params)
	scope := Params{Project: params.Project}
	type ranked struct {
		repo string
		row  RailRow
	}
	byGroup := map[RailGroupKey][]ranked{}
	for _, r := range rows {
		key, ok := railGroupOf(r)
		if !ok {
			continue
		}
		row := RailRow{
			URL: r.URL, Ref: r.Ticket(), Title: r.Title, Feature: featureTitle(r), Glyph: r.Glyph,
			Path:  scope.withScope(cmp.Or(viewkit.SessionPath(r.URL), ticketsPath)),
			Trail: railTrail(r, key, now),
		}
		if r.Intent.IsSome() {
			row.Glyph = r.Intent.Unwrap().Glyph
		}
		row.Current = params.Sel != "" && params.Sel == viewkit.SessionPath(r.URL)
		byGroup[key] = append(byGroup[key], ranked{repo: r.Repo, row: row})
	}

	var groups []RailGroup
	for _, key := range railOrder {
		members := byGroup[key]
		if len(members) == 0 {
			continue
		}
		slices.SortFunc(members, func(a, b ranked) int {
			return cmp.Or(
				cmp.Compare(glyphRank(a.row.Glyph), glyphRank(b.row.Glyph)),
				cmp.Compare(a.repo, b.repo),
				cmp.Compare(refNumber(a.row.URL), refNumber(b.row.URL)),
				cmp.Compare(a.row.URL, b.row.URL),
			)
		})
		g := RailGroup{
			Key: key, Title: railTitles[key], Count: strconv.Itoa(len(members)), Open: key != RailDone,
			Rows: make([]RailRow, len(members)),
		}
		for i, m := range members {
			g.Rows[i] = m.row
		}
		groups = append(groups, g)
	}
	return nonNil(groups)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func glyphRank(glyph derive.GlyphWord) int {
	if glyph == derive.GlyphFailed {
		return 0
	}
	return 1
}

func refNumber(ticketURL string) int {
	n, err := strconv.Atoi(path.Base(ticketURL))
	if err != nil {
		return 0
	}
	return n
}
