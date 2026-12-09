package view

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const (
	factoryPath       = "/factory"
	factoryMergedCap  = 10
	factoryBlockedCap = 4
	reviewPressure    = 3
)

type LaneBy string

const (
	LaneByNone    LaneBy = ""
	LaneByProject LaneBy = "project"
	LaneByFeature LaneBy = "feature"
	LaneByRepo    LaneBy = "repo"
)

type FactoryTab string

const (
	TabQueue    FactoryTab = "queue"
	TabPipeline FactoryTab = "pipeline"
)

type QueueRow struct {
	Pos  int    `json:"pos"`
	Row  Row    `json:"row"`
	Line string `json:"line"`
}

type Slots struct {
	Aside     string `json:"aside"`
	Free      int    `json:"free"`
	FreeLabel string `json:"free_label"`
	FreeNote  string `json:"free_note"`
	Pct       int    `json:"pct"`
	Running   []Row  `json:"running"`
}

type FactoryKPI struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub"`
}

type FeatureWaves struct {
	Name  string     `json:"name"`
	Path  string     `json:"path"`
	Line  string     `json:"line"`
	Pct   int        `json:"pct"`
	Next  string     `json:"next"`
	Waves []WaveView `json:"waves"`
}

type FactoryParams struct {
	Params     `tstype:",extends"`
	Tab        FactoryTab `json:"tab"`
	BlockedAll bool       `json:"blocked_all"`
	By         LaneBy     `json:"by"`
	Closed     []string   `json:"closed"`
}

type Factory struct {
	Scope        ScopeBar                 `json:"scope"`
	Counts       FactoryCounts            `json:"counts"`
	Pause        PauseView                `json:"pause"`
	Lanes        []Lane                   `json:"lanes"`
	LaneTabs     []viewkit.ScopeTab       `json:"lane_tabs"`
	ExpandAll    string                   `json:"expand_all"`
	CollapseAll  string                   `json:"collapse_all"`
	FloorPath    string                   `json:"floor_path"`
	PollSeconds  int                      `json:"poll_seconds"`
	Tab          FactoryTab               `json:"tab"`
	Sub          string                   `json:"sub"`
	KPIs         []FactoryKPI             `json:"kpis"`
	Queue        []QueueRow               `json:"queue"`
	QueueNote    string                   `json:"queue_note"`
	QueueEmpty   string                   `json:"queue_empty"`
	Waiting      []Row                    `json:"waiting"`
	WaitingNote  string                   `json:"waiting_note"`
	WaitingEmpty string                   `json:"waiting_empty"`
	Slots        Slots                    `json:"slots"`
	Waves        []FeatureWaves           `json:"waves"`
	Paused       option.Option[PauseView] `json:"paused"`

	Empty option.Option[viewkit.EmptyState] `json:"empty"`
}

type PauseView struct {
	Cause  derive.PauseCause `json:"cause"`
	Line   string            `json:"line"`
	Action Action            `json:"action"`
}

type PauseResult struct {
	Toast string `json:"toast"`
}

const (
	launchPausePath  = "/api/launch/pause"
	launchResumePath = "/api/launch/resume"
)

func newPauseView(owner option.Option[time.Time], usage bool) PauseView {
	if since, ok := owner.Get(); ok {
		return PauseView{
			Cause:  derive.PauseOwner,
			Line:   "Launching paused by you since " + since.Local().Format("15:04 Mon 2 Jan"),
			Action: Action{Label: "Resume", Path: launchResumePath, Primary: true},
		}
	}
	pause := Action{Label: "Pause launching", Path: launchPausePath}
	if usage {
		return PauseView{Cause: derive.PauseUsage, Line: "Launching paused by usage until spend drops", Action: pause}
	}
	return PauseView{Line: "Launching", Action: pause}
}

type Lane struct {
	Key      string              `json:"key"`
	Name     string              `json:"name"`
	Mark     viewkit.ProjectMark `json:"mark"`
	Columns  []Column            `json:"columns"`
	Segments []LaneSegment       `json:"segments"`
	Count    int                 `json:"count"`
	Working  int                 `json:"working"`
	NeedsYou int                 `json:"needs_you"`
	Open     bool                `json:"open"`
	Toggle   string              `json:"toggle"`
}

type LaneSegment struct {
	Glyph derive.GlyphWord `json:"glyph"`
	Title string           `json:"title"`
	Count int              `json:"count"`
}

func (by LaneBy) lane(r Row) (key, name string) {
	switch by {
	case LaneByProject:
		return "p:" + r.Project, cmp.Or(r.Project, "No project")
	case LaneByFeature:
		return "f:" + r.Feature, cmp.Or(strings.TrimPrefix(r.Feature, "project:"), "No feature")
	case LaneByRepo:
		return "r:" + r.Repo, cmp.Or(r.Repo, "No repo")
	case LaneByNone:
	}
	return "", ""
}

type FactoryCounts struct {
	Working   int `json:"working"`
	NeedsYou  int `json:"needs_you"`
	Reviewing int `json:"reviewing"`
	Merged    int `json:"merged"`
}

type Column struct {
	Stage    derive.Stage       `json:"stage"`
	Glyph    derive.GlyphWord   `json:"glyph"`
	Title    string             `json:"title"`
	Empty    string             `json:"empty"`
	Cards    []Card             `json:"cards"`
	Total    int                `json:"total"`
	Hidden   int                `json:"hidden"`
	More     string             `json:"more"`
	Fewer    string             `json:"fewer"`
	SeeAll   string             `json:"see_all"`
	Oldest   option.Option[Age] `json:"oldest"`
	Pressure bool               `json:"pressure"`
}

type Card struct {
	Row          `tstype:",extends"`
	Flagged      bool   `json:"flagged"`
	Selectable   bool   `json:"selectable"`
	WillArm      bool   `json:"will_arm"`
	FeatureTitle string `json:"feature_title"`
}

func newCard(r Row) Card {
	flagged := r.Stage != derive.StageReview && (r.Glyph == derive.GlyphFailed || r.Glyph == derive.GlyphAttention)
	return Card{
		Row: r, Flagged: flagged, Selectable: r.Selectable(), WillArm: r.WillArm(), FeatureTitle: featureTitle(r),
	}
}

func oldestInStage(cards []Card) option.Option[Age] {
	oldest := option.None[Age]()
	for _, c := range cards {
		if age, ok := c.InStage.Get(); ok && (oldest.IsNone() || age.Stamp < oldest.Unwrap().Stamp) {
			oldest = c.InStage
		}
	}
	return oldest
}

func (c Card) TransitionName() string {
	return "card-" + c.DetailID()
}

var factoryColumns = []struct {
	Stage derive.Stage
	Glyph derive.GlyphWord
	Title string
	Empty string
}{
	{derive.StageBlocked, derive.GlyphBlocked, "Blocked", "Nothing waiting on a blocker"},
	{derive.StageReady, derive.GlyphReady, "Ready", "Nothing ready to launch"},
	{derive.StageWorking, derive.GlyphRunning, "Agent working", "No agents running"},
	{derive.StagePR, derive.GlyphChecking, "PR / CI", "No PRs in checks"},
	{derive.StageReview, derive.GlyphAttention, "Review me", "Nothing waiting on you"},
	{derive.StageMerged, derive.GlyphDone, "Merged", "Nothing merged yet"},
}

func (r *Reader) Factory(ctx context.Context, now time.Time, params FactoryParams) (Factory, error) {
	f, err := r.loadFrame(ctx, now, params.Params)
	if err != nil {
		return Factory{}, fmt.Errorf("load frame: %w", err)
	}
	rows, err := r.spentRows(ctx, f)
	if err != nil {
		return Factory{}, err
	}
	fp := params
	fp.Params = f.params
	if fp.Tab != TabPipeline {
		fp.Tab = TabQueue
	}
	switch fp.By {
	case LaneByProject, LaneByFeature, LaneByRepo, LaneByNone:
	default:
		fp.By = LaneByNone
	}
	scoped := rowsIn(scopeGroups(rows, fp.Params, f.project))
	settled, err := r.recentMergedRows(ctx, f, factoryMergedCap+1)
	if err != nil {
		return Factory{}, err
	}
	lanes, counts := buildFloor(slices.Concat(scoped, settled), fp)
	owner, err := r.reconcile.LaunchPause(ctx)
	if err != nil {
		return Factory{}, fmt.Errorf("load launch pause: %w", err)
	}
	empty, err := factoryConsole(f, len(scoped))
	if err != nil {
		return Factory{}, fmt.Errorf("build empty state: %w", err)
	}
	page := Factory{
		Pause:       newPauseView(owner, f.chrome.SpendPaused.IsSome()),
		Scope:       BuildScopeBar(rows, fp.query(false, fp.Closed)),
		Counts:      counts,
		Lanes:       lanes,
		LaneTabs:    fp.laneTabs(),
		FloorPath:   fp.path(fp.BlockedAll, fp.Closed),
		PollSeconds: r.boardPollSeconds,
		Tab:         fp.Tab,
		Empty:       empty,
	}
	page.fillQueue(f.snap, limitOf(deriveGauge("five-hour", agentlog.FiveHour, f.spent, f.now), f.now), rows, scoped)
	if fp.By != LaneByNone {
		page.ExpandAll = fp.path(fp.BlockedAll, nil)
		keys := make([]string, len(lanes))
		for i, l := range lanes {
			keys[i] = l.Key
		}
		page.CollapseAll = fp.path(fp.BlockedAll, keys)
	}
	return page, nil
}

func (fp FactoryParams) query(blockedAll bool, closed []string) url.Values {
	q := url.Values{}
	scope := map[string]string{"project": fp.Project, "feature": fp.Feature, "repo": fp.Repo, "by": string(fp.By)}
	for k, v := range scope {
		if v != "" {
			q.Set(k, v)
		}
	}
	if fp.Tab == TabPipeline {
		q.Set("tab", string(TabPipeline))
	}
	if blockedAll {
		q.Set("blocked", "all")
	}
	if len(closed) > 0 {
		q["closed"] = closed
	}
	return q
}

func (fp FactoryParams) path(blockedAll bool, closed []string) string {
	return withQuery(factoryPath, fp.query(blockedAll, closed).Encode())
}

func (fp FactoryParams) laneTabs() []viewkit.ScopeTab {
	var tabs []viewkit.ScopeTab
	for _, t := range []struct {
		by    LaneBy
		label string
	}{{LaneByNone, "None"}, {LaneByProject, "Project"}, {LaneByFeature, "Feature"}, {LaneByRepo, "Repo"}} {
		next := fp
		next.By = t.by
		tabs = append(tabs, viewkit.ScopeTab{
			Label: t.label, Path: next.path(fp.BlockedAll, fp.Closed), Current: t.by == fp.By,
		})
	}
	return tabs
}

func (fp FactoryParams) toggled(key string) []string {
	if slices.Contains(fp.Closed, key) {
		return slices.DeleteFunc(slices.Clone(fp.Closed), func(k string) bool { return k == key })
	}
	return append(slices.Clone(fp.Closed), key)
}

type laneBuild struct {
	Lane
	byStage map[derive.Stage][]Card
}

func buildFloor(rows []Row, fp FactoryParams) ([]Lane, FactoryCounts) {
	var counts FactoryCounts
	builds := map[string]*laneBuild{}
	newBuild := func(key, name string, mark viewkit.ProjectMark) *laneBuild {
		b := &laneBuild{Lane: Lane{Key: key, Name: name, Mark: mark}, byStage: map[derive.Stage][]Card{}}
		builds[key] = b
		return b
	}
	if fp.By == LaneByNone {
		newBuild("", "", viewkit.ProjectMark{})
	}
	for _, r := range rows {
		if r.Stage == derive.StageNone {
			continue
		}
		key, name := fp.By.lane(r)
		b, ok := builds[key]
		if !ok {
			mark := r.Mark()
			if fp.By == LaneByRepo {
				mark = viewkit.ProjectMark{}
			}
			b = newBuild(key, name, mark)
		}
		c := newCard(r)
		b.byStage[r.Stage] = append(b.byStage[r.Stage], c)
		b.Count++
		if r.Alive {
			b.Working++
			counts.Working++
		}
		if c.Flagged {
			b.NeedsYou++
			counts.NeedsYou++
		}
		switch r.Stage {
		case derive.StageReview:
			counts.Reviewing++
		case derive.StageMerged:
			counts.Merged++
		case derive.StageNone, derive.StageBlocked, derive.StageReady, derive.StageWorking, derive.StagePR:
		}
	}

	lanes := make([]Lane, 0, len(builds))
	for _, b := range builds {
		b.Open = b.Key == "" || !slices.Contains(fp.Closed, b.Key)
		b.Toggle = fp.path(fp.BlockedAll, fp.toggled(b.Key))
		for _, def := range factoryColumns {
			if n := len(b.byStage[def.Stage]); n > 0 {
				b.Segments = append(b.Segments, LaneSegment{Glyph: def.Glyph, Title: def.Title, Count: n})
			}
		}
		if b.Open {
			b.Columns = floorColumns(b.byStage, fp)
		}
		lanes = append(lanes, b.Lane)
	}
	slices.SortFunc(lanes, func(a, b Lane) int {
		return cmp.Or(compareFold(a.Name, b.Name), cmp.Compare(a.Key, b.Key))
	})
	return lanes, counts
}

func floorColumns(byStage map[derive.Stage][]Card, fp FactoryParams) []Column {
	blockedAll := fp.BlockedAll
	more := fp.path(true, fp.Closed)
	fewer := fp.path(false, fp.Closed)
	p := fp.Params
	columns := make([]Column, len(factoryColumns))
	for i, def := range factoryColumns {
		cards := byStage[def.Stage]
		col := Column{Stage: def.Stage, Glyph: def.Glyph, Title: def.Title, Empty: def.Empty, Total: len(cards)}
		switch def.Stage {
		case derive.StageMerged:
			slices.SortStableFunc(cards, func(a, b Card) int { return cmp.Compare(b.Updated.Stamp, a.Updated.Stamp) })
			if len(cards) > factoryMergedCap {
				cards = cards[:factoryMergedCap]
				col.SeeAll = Params{
					Filter: SectionDone, Project: p.Project, Feature: p.Feature, Repo: p.Repo, All: true,
				}.PagePath()
			}
		case derive.StageBlocked:
			switch {
			case blockedAll && len(cards) > factoryBlockedCap:
				col.Fewer = fewer
			case !blockedAll && len(cards) > factoryBlockedCap:
				col.Hidden = len(cards) - factoryBlockedCap
				col.More = more
				cards = cards[:factoryBlockedCap]
			}
		case derive.StageNone, derive.StageReady, derive.StageWorking, derive.StagePR, derive.StageReview:
			slices.SortStableFunc(cards, func(a, b Card) int {
				if a.Flagged != b.Flagged {
					if a.Flagged {
						return -1
					}
					return 1
				}
				return cmp.Compare(a.Updated.Stamp, b.Updated.Stamp)
			})
		}
		if def.Stage == derive.StageReview {
			col.Oldest = oldestInStage(cards)
			col.Pressure = len(cards) >= reviewPressure
		}
		col.Cards = cards
		columns[i] = col
	}
	return columns
}

type ScopeBar struct {
	AllProjects viewkit.ScopeTab   `json:"all_projects"`
	Projects    []viewkit.ScopeTab `json:"projects"`
	Features    []viewkit.ScopeTab `json:"features"`
	Repos       []viewkit.ScopeTab `json:"repos"`
	Clear       string             `json:"clear"`
}

func BuildScopeBar(rows []Row, q url.Values) ScopeBar {
	project, feature, repo := q.Get("project"), q.Get("feature"), q.Get("repo")
	pathWith := func(set map[string]string) string {
		next := url.Values{}
		for k, vs := range q {
			if vs = slices.DeleteFunc(slices.Clone(vs), func(v string) bool { return v == "" }); len(vs) > 0 {
				next[k] = vs
			}
		}
		for k, v := range set {
			next.Del(k)
			if v != "" {
				next.Set(k, v)
			}
		}
		return withQuery(factoryPath, next.Encode())
	}
	pickProject := func(v string) string {
		return pathWith(map[string]string{"project": v, "feature": "", "repo": "", "closed": ""})
	}
	toggle := func(key, current string) func(string) string {
		return func(value string) string {
			if value == current {
				value = ""
			}
			return pathWith(map[string]string{key: value})
		}
	}

	inProject := rows
	if project != "" {
		inProject = slices.DeleteFunc(slices.Clone(rows), func(r Row) bool { return r.Project != project })
	}
	bar := ScopeBar{
		AllProjects: viewkit.ScopeTab{
			Label:   "All projects",
			Path:    pickProject(""),
			Count:   unmergedCount(rows),
			Current: project == "",
		},
		Projects: scopeTabs(rows, func(r Row) (string, string) { return r.Project, r.Project }, project,
			func(v string) string {
				if v == project {
					v = ""
				}
				return pickProject(v)
			}),
		Features: scopeTabs(inProject, func(r Row) (string, string) { return r.Feature, featureTitle(r) }, feature,
			toggle("feature", feature)),
		Repos: scopeTabs(inProject, func(r Row) (string, string) { return r.Repo, r.Repo }, repo,
			toggle("repo", repo)),
	}
	if feature != "" || repo != "" {
		bar.Clear = pathWith(map[string]string{"feature": "", "repo": ""})
	}
	return bar
}

func unmergedCount(rows []Row) int {
	n := 0
	for _, r := range rows {
		if r.State != derive.PRMerged {
			n++
		}
	}
	return n
}

func scopeTabs(
	rows []Row, of func(Row) (value, label string), current string, pathFor func(string) string,
) []viewkit.ScopeTab {
	tabs := map[string]viewkit.ScopeTab{}
	for _, r := range rows {
		value, label := of(r)
		if value == "" {
			continue
		}
		tab, ok := tabs[value]
		if !ok {
			tab = viewkit.ScopeTab{Label: label, Mark: r.Mark(), Path: pathFor(value), Current: value == current}
		}
		if r.State != derive.PRMerged {
			tab.Count++
		}
		tabs[value] = tab
	}
	out := slices.Collect(maps.Values(tabs))
	slices.SortFunc(out, func(a, b viewkit.ScopeTab) int { return compareFold(a.Label, b.Label) })
	return out
}
