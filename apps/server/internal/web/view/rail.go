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

const RailClosedSeparator = "|"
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
	rail := railFromFrame(f, RailParams{})
	chrome.Home = true
	home := Home{Chrome: chrome, Target: ticketsPath}
	if len(rail.NeedsYou) > 0 {
		home.Target = rail.NeedsYou[0].Path
	}
	return home, nil
}

const railSettledKey = "settled"

type Rail struct {
	Nav      RailNav         `json:"nav"`
	NeedsYou []RailItem      `json:"needs_you"`
	Features []RailFeature   `json:"features"`
	Settled  RailSettled     `json:"settled"`
	Gauges   []viewkit.Gauge `json:"gauges"`
	Health   RailHealth      `json:"health"`
	Query    string          `json:"query"`
}

type RailItem struct {
	URL       string              `json:"url"`
	Ref       string              `json:"ref"`
	Title     string              `json:"title"`
	Repo      string              `json:"repo"`
	Feature   string              `json:"feature"`
	Project   viewkit.ProjectMark `json:"project"`
	Glyph     derive.GlyphWord    `json:"glyph"`
	Label     string              `json:"label"`
	Detail    string              `json:"detail"`
	Verb      derive.Verb         `json:"verb"`
	Pending   bool                `json:"pending"`
	Refusal   string              `json:"refusal"`
	Reply     bool                `json:"reply"`
	Path      string              `json:"path"`
	Selected  bool                `json:"selected"`
	Started   string              `json:"started"`
	Updated   Age                 `json:"updated"`
	Last      string              `json:"last"`
	Protected bool                `json:"protected"`
	PRURL     string              `json:"prurl"`
}

type RailFeature struct {
	Key     string                `json:"key"`
	Name    string                `json:"name"`
	Open    bool                  `json:"open"`
	Marks   []viewkit.ProjectMark `json:"marks"`
	Working []RailItem            `json:"working"`
	Waiting []RailItem            `json:"waiting"`
	Blocked int                   `json:"blocked"`
	Ready   int                   `json:"ready"`
	Merged  int                   `json:"merged"`
	Total   int                   `json:"total"`
}

type RailSettled struct {
	Key   string     `json:"key"`
	Open  bool       `json:"open"`
	Items []RailItem `json:"items"`
}

type RailNav struct {
	Items    []NavItem                          `json:"items"`
	Launch   NavItem                            `json:"launch"`
	Scope    string                             `json:"scope"`
	Project  option.Option[viewkit.ProjectMark] `json:"project"`
	Running  int                                `json:"running"`
	Unscoped bool                               `json:"unscoped"`
	Scopes   []ScopeChoice                      `json:"scopes"`
}

type RailHealth struct {
	Observe Age                      `json:"observe"`
	Stale   bool                     `json:"stale"`
	Error   option.Option[TickError] `json:"error"`
}

type RailParams struct {
	Sel     string   `json:"sel"`
	Closed  []string `json:"closed"`
	Query   string   `json:"query"`
	Project string   `json:"project"`
	Repo    string   `json:"repo"`
	NavKey  string   `json:"nav_key"`

	ProjectRepos []string `json:"project_repos"`
}

func RailNavKey(currentURL string) string {
	u, err := url.Parse(currentURL)
	if err != nil {
		return ""
	}
	section, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	switch section {
	case "factory":
		return keyFactory
	case "insights":
		return keyInsights
	case "repos":
		return keyRepos
	case "launch":
		return keyLaunch
	case "activity", "build", "dev":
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
	rail := BuildRail(f.rows, f.now, params)
	rail.Nav = railNav(f.chrome, params.NavKey)
	rail.Gauges = nonNil(f.chrome.Gauges)
	rail.Health = RailHealth{
		Observe: f.chrome.Observe, Stale: f.chrome.ObserveStale, Error: f.chrome.LastError,
	}
	return rail
}

func railNav(c Chrome, key string) RailNav {
	c.Nav = slices.Clone(c.Nav)
	c.setCurrent(key)
	nav := RailNav{
		Items: c.Nav, Launch: c.Launch, Running: c.Running, Scopes: nonNil(c.ScopeMenu),
		Scope:    cmp.Or(c.ProjectScope, c.RepoScope, "All projects"),
		Unscoped: c.ProjectScope == "" && c.RepoScope == "",
	}
	if c.ProjectScope != "" {
		nav.Project = option.Some(viewkit.ProjectMark{Name: c.ProjectScope, Hue: c.ProjectHue})
	}
	return nav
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

func BuildRail(rows []Row, now time.Time, params RailParams) Rail {
	rows = scopeRailRows(rows, params)
	scope := Params{Project: params.Project}
	item := func(r Row) RailItem {
		_, featureName := railFeatureKey(r)
		it := RailItem{
			URL: r.URL, Ref: r.Ticket(), Title: r.Title, Repo: r.Repo, Feature: featureName, Glyph: r.Glyph,
			Project: r.Mark(), Label: r.Label,
			Detail: r.Detail, Path: scope.withScope(cmp.Or(viewkit.SessionPath(r.URL), ticketsPath)),
			Updated: r.Updated, Last: r.Last, Protected: len(r.Protected) > 0, Refusal: r.Refusal, PRURL: r.PRURL,
		}
		it.Selected = params.Sel != "" && params.Sel == viewkit.SessionPath(r.URL)
		it.Reply = r.AwaitingInput() && r.FollowUpAvailable() && r.Detail != ""
		if it.Reply {
			it.Last = ""
		}
		for _, verb := range r.Verbs {
			if !it.Reply && verb != derive.VerbFollowUp && verb != derive.VerbLaunch {
				it.Verb = verb
				break
			}
		}
		it.Pending = it.Verb != "" && slices.Contains(r.PendingVerbs, it.Verb)
		if r.Intent.IsSome() {
			st := r.Intent.Unwrap()
			it.Glyph, it.Label = st.Glyph, intentLabel(st)
			if st.Outcome == derive.IntentFailed {
				it.Detail = st.Detail
			}
		}
		if r.Alive && r.Glyph == derive.GlyphRunning {
			it.Started = now.Add(-time.Duration(r.ElapsedSeconds) * time.Second).UTC().Format(time.RFC3339)
		}
		return it
	}
	open := func(key string) bool { return !slices.Contains(params.Closed, key) }
	byRepoThenRef := func(a, b RailItem) int {
		return cmp.Or(cmp.Compare(a.Repo, b.Repo), cmp.Compare(refNumber(a.URL), refNumber(b.URL)), cmp.Compare(a.URL, b.URL))
	}

	var rail Rail
	byFeature := map[string][]Row{}
	for _, r := range rows {
		group, _ := derive.RailGroup(r.Glyph)
		switch {
		case group == derive.GroupNeedsYou:
			rail.NeedsYou = append(rail.NeedsYou, item(r))
		case group == derive.GroupSettled && r.Worktree != "":
			if settled := item(r); !settled.Pending {
				rail.Settled.Items = append(rail.Settled.Items, settled)
			}
		}
		key, _ := railFeatureKey(r)
		byFeature[key] = append(byFeature[key], r)
	}

	slices.SortFunc(rail.NeedsYou, func(a, b RailItem) int {
		return cmp.Or(cmp.Compare(glyphRank(a.Glyph), glyphRank(b.Glyph)), byRepoThenRef(a, b))
	})
	slices.SortFunc(rail.Settled.Items, byRepoThenRef)
	rail.Settled.Key = railSettledKey
	rail.Settled.Open = open(railSettledKey)

	for key, members := range byFeature {
		_, name := railFeatureKey(members[0])
		f := RailFeature{Key: key, Name: name, Open: open(key)}
		f.Total = len(members)
		for _, r := range members {
			if mark := r.Mark(); mark.Name != "" && !slices.Contains(f.Marks, mark) {
				f.Marks = append(f.Marks, mark)
			}
			switch r.Glyph {
			case derive.GlyphReady:
				f.Ready++
			case derive.GlyphBlocked:
				f.Blocked++
			case derive.GlyphDone:
				f.Merged++
			case derive.GlyphUnknown, derive.GlyphFailed, derive.GlyphAttention, derive.GlyphRunning,
				derive.GlyphPending, derive.GlyphChecking:
			}
			if group, folded := derive.RailGroup(r.Glyph); group != derive.GroupInFlight || folded {
				continue
			}
			if r.Glyph == derive.GlyphRunning {
				f.Working = append(f.Working, item(r))
			} else {
				f.Waiting = append(f.Waiting, item(r))
			}
		}
		if len(f.Working)+len(f.Waiting) == 0 {
			continue
		}
		slices.SortFunc(f.Working, byRepoThenRef)
		slices.SortFunc(f.Waiting, byRepoThenRef)
		slices.SortFunc(f.Marks, compareMarks)
		rail.Features = append(rail.Features, f)
	}
	slices.SortFunc(rail.Features, func(a, b RailFeature) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Key, b.Key))
	})
	return nonNilRail(filterRail(rail, params.Query))
}

func nonNilRail(rail Rail) Rail {
	rail.NeedsYou = nonNil(rail.NeedsYou)
	rail.Features = nonNil(rail.Features)
	rail.Settled.Items = nonNil(rail.Settled.Items)
	for i, f := range rail.Features {
		rail.Features[i].Working = nonNil(f.Working)
		rail.Features[i].Waiting = nonNil(f.Waiting)
		rail.Features[i].Marks = nonNil(f.Marks)
	}
	return rail
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func filterRail(rail Rail, query string) Rail {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return rail
	}
	keep := func(items []RailItem) []RailItem {
		return slices.DeleteFunc(slices.Clone(items), func(it RailItem) bool {
			return !matchesAll(terms, it.Ref, strings.TrimPrefix(it.Ref, "#"), it.Title, it.Repo, it.Feature)
		})
	}

	rail.Query = strings.TrimSpace(query)
	rail.NeedsYou = keep(rail.NeedsYou)

	var features []RailFeature
	for _, f := range rail.Features {
		if !matchesAll(terms, f.Name) {
			f.Working, f.Waiting = keep(f.Working), keep(f.Waiting)
		}
		if len(f.Working)+len(f.Waiting) == 0 {
			continue
		}
		f.Open = true
		features = append(features, f)
	}
	rail.Features = features

	rail.Settled.Items = keep(rail.Settled.Items)
	rail.Settled.Open = true
	return rail
}

func matchesAll(terms []string, fields ...string) bool {
	return !slices.ContainsFunc(terms, func(term string) bool {
		return !slices.ContainsFunc(fields, func(field string) bool {
			return strings.Contains(strings.ToLower(field), term)
		})
	})
}

func railFeatureKey(r Row) (key, name string) {
	if r.Feature == "" {
		return "repo:" + r.Repo, r.Repo
	}
	return "feature:" + r.Feature, r.Feature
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
