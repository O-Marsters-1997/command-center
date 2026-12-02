package view

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/apperr"
	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	"github.com/O-Marsters-1997/command-center/internal/plan/spend"
	"github.com/O-Marsters-1997/command-center/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/viewkit"
)

const observeStaleFloor = 60 * time.Second

func observeStaleAfter(interval time.Duration) time.Duration {
	return max(observeStaleFloor, 2*interval)
}

const eventPageSize = 500

func EachTicketEvent(
	ctx context.Context, st *store.Store, ticketURL string, afterID int64, fn func(store.Event) error,
) error {
	for {
		page, err := st.TicketEventsAfter(ctx, ticketURL, afterID, eventPageSize)
		if err != nil {
			return fmt.Errorf("read ticket events for %s: %w", ticketURL, err)
		}
		for _, e := range page {
			if err := fn(e); err != nil {
				return err
			}
			afterID = e.ID
		}
		if len(page) < eventPageSize {
			return nil
		}
	}
}

type Board struct {
	Chrome           `tstype:",extends"`
	Groups           []Group            `json:"groups"`
	Sections         []Section          `json:"sections"`
	Tabs             []FilterTab        `json:"tabs"`
	Context          RowContext         `json:"context"`
	BoardPath        string             `json:"board_path"`
	BoardPollSeconds int                `json:"board_poll_seconds"`
	Launched         option.Option[Age] `json:"launched"`
	TicketCount      int                `json:"ticket_count"`
	OpenCount        int                `json:"open_count"`
	FeatureCount     int                `json:"feature_count"`
	ProjectCount     int                `json:"project_count"`
	WaveCount        int                `json:"wave_count"`
	LaunchCount      int                `json:"launch_count"`

	in    plan.Input
	snap  plan.Snapshot
	repos []store.Repo
	split map[agentlog.Window]windowSplit
}

func (r *Reader) sessionRow(ctx context.Context, now time.Time, ref SessionRef) (Board, Row, error) {
	board, err := r.Board(ctx, now, Params{})
	if err != nil {
		return Board{}, Row{}, fmt.Errorf("load board: %w", err)
	}
	row, ok := board.rowFor(ref)
	if !ok {
		return Board{}, Row{}, ErrSessionNotFound
	}
	return board, row, nil
}

func (r *Reader) readSessionRow(ctx context.Context, now time.Time, ref SessionRef) (Board, Row, error) {
	board, err := r.Board(ctx, now, Params{})
	if err != nil {
		return Board{}, Row{}, fmt.Errorf("load board: %w", err)
	}
	if row, ok := board.rowFor(ref); ok {
		return board, row, nil
	}
	url := "https://github.com/" + ref.Owner + "/" + ref.Name + "/issues/" + ref.N
	ticket, err := r.store.MergedWithdrawnTicket(ctx, url)
	if errors.Is(err, store.ErrNotFound) {
		return Board{}, Row{}, ErrSessionNotFound
	}
	if err != nil {
		return Board{}, Row{}, fmt.Errorf("load merged ticket: %w", err)
	}
	return board, mergedRow(ticket), nil
}

func mergedRow(t store.Ticket) Row {
	return Row{
		URL: t.URL, Ref: ticketRef(t.URL), Repo: t.Repo, Feature: t.Feature, Title: t.Title, Branch: t.Branch,
		State: plan.PRMerged, Stage: plan.StageMerged, Label: plan.PRMerged.Label(), Glyph: plan.PRMerged.Glyph(),
		SessionPath: viewkit.SessionPath(t.URL),
	}
}

func distinctCount(rows []Row, of func(Row) string) int {
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		if v := of(r); v != "" {
			seen[v] = true
		}
	}
	return len(seen)
}

func (b Board) rowFor(ref SessionRef) (Row, bool) {
	rows := rowsIn(b.Groups)
	ref.Run = 0
	i := slices.IndexFunc(rows, func(r Row) bool {
		found, err := ParseSessionRef(plan.TicketURL(r.URL))
		return err == nil && found == ref
	})
	if i < 0 {
		return Row{}, false
	}
	return rows[i], true
}

var ErrInvalidInput = apperr.Invalid("invalid request")

type Reader struct {
	store            *store.Store
	dataDir          string
	spendLimit5h     int
	boardPollSeconds int
	spend            *SpendCache
	insights         *insights.Module
}

func (r *Reader) UseInsights(m *insights.Module) { r.insights = m }

func (r *Reader) Scope(ctx context.Context, now time.Time, repo, feature string) (insights.Scope, error) {
	f, err := r.loadFrame(ctx, now, Params{Repo: repo, Feature: feature})
	if err != nil {
		return insights.Scope{}, fmt.Errorf("load frame: %w", err)
	}
	repos := make([]viewkit.ScopeTab, len(f.repos))
	for i, repo := range f.repos {
		repos[i] = viewkit.ScopeTab{Label: repo.Name}
	}
	settings := f.in.Obs.Settings
	return insights.Scope{
		Repo: f.params.Repo, Feature: f.params.Feature, Repos: repos,
		Features: distinctFeatures(f.tickets),
		Stages:   settings[f.params.Repo].Insights.Stages,
		Rollups:  rollupChecks(f.repos, settings),
		Fit:      f.split[agentlog.SevenDay].Fit,
		Limits:   f.chrome.Gauges,
	}, nil
}

func rollupChecks(repos []store.Repo, settings map[string]plan.RepoSettings) map[string][]string {
	rollups := make(map[string][]string, len(repos))
	for _, repo := range repos {
		rollups[repo.Name] = plan.DefaultRollupChecks
		if checks := settings[repo.Name].Insights.RollupChecks; len(checks) > 0 {
			rollups[repo.Name] = checks
		}
	}
	return rollups
}

type ReaderSettings struct {
	BoardPollSeconds int `json:"board_poll_seconds"`
	SpendLimit5h     int `json:"spend_limit5h"`
}

func NewReader(st *store.Store, dataDir string, settings ReaderSettings) *Reader {
	return &Reader{
		store:            st,
		dataDir:          dataDir,
		boardPollSeconds: settings.BoardPollSeconds,
		spendLimit5h:     settings.SpendLimit5h,
		spend:            NewSpendCache(),
	}
}

func (r *Reader) Snapshot(ctx context.Context, now time.Time) (plan.Snapshot, error) {
	in, err := r.store.PlanInput(ctx)
	if err != nil {
		return plan.Snapshot{}, fmt.Errorf("load plan input: %w", err)
	}
	in.Now = now
	return plan.Daemon{Workflows: config.Workflows()}.Derive(in), nil
}

func (r *Reader) Board(ctx context.Context, now time.Time, params Params) (Board, error) {
	f, err := r.loadFrame(ctx, now, params)
	if err != nil {
		return Board{}, fmt.Errorf("load frame: %w", err)
	}
	params = f.params
	rows, err := r.spentRows(ctx, f)
	if err != nil {
		return Board{}, err
	}
	groups := scopeGroups(rows, params, f.project)
	chrome := f.chrome
	chrome.titled(cmp.Or(params.Feature, f.project.Name, params.Repo, "Tickets"))
	scoped := rowsIn(groups)
	chrome.Crumbs = []Crumb{{Label: "All tickets"}}
	if params.Feature != "" {
		chrome.Crumbs = featureCrumbs(scoped, params.Feature)
	}
	sections := Sectioned(scoped)
	blocking := make(map[plan.TicketURL][]plan.TicketURL, len(scoped))
	for _, row := range scoped {
		blocking[plan.TicketURL(row.URL)] = plan.TicketURLs(row.BlockedBy)
	}
	launched := option.None[Age]()
	if params.Feature != "" {
		at, err := r.store.FeatureFirstLaunch(ctx, params.Feature)
		switch {
		case err == nil:
			launched = option.Some(relative(now, at))
		case !errors.Is(err, store.ErrNotFound):
			return Board{}, fmt.Errorf("load feature first launch: %w", err)
		}
	}
	context := ContextFeature
	if params.Feature != "" {
		context = ContextRepo
	}
	return Board{
		Context:          context,
		Launched:         launched,
		TicketCount:      len(scoped),
		OpenCount:        openCount(scoped),
		FeatureCount:     distinctCount(scoped, func(r Row) string { return r.Feature }),
		ProjectCount:     distinctCount(scoped, func(r Row) string { return r.Project }),
		WaveCount:        plan.WaveCount(blocking),
		LaunchCount:      len(slices.DeleteFunc(slices.Clone(scoped), func(r Row) bool { return !r.Launchable })),
		Chrome:           chrome,
		Groups:           groups,
		Sections:         filterSections(sections, params.Filter),
		Tabs:             filterTabs(sections, params),
		BoardPath:        params.BoardPath(),
		BoardPollSeconds: r.boardPollSeconds,
		in:               f.in,
		snap:             f.snap,
		repos:            f.repos,
		split:            f.split,
	}, nil
}

func (r *Reader) spentRows(ctx context.Context, f frame) ([]Row, error) {
	ticketSpend, err := r.store.BoardTicketSpend(ctx, f.params.Repo, f.params.Feature)
	if err != nil {
		return nil, fmt.Errorf("load board ticket spend: %w", err)
	}
	rows := slices.Clone(f.rows)
	if err := applySpend(rows, r.spend); err != nil {
		return nil, fmt.Errorf("apply spend: %w", err)
	}
	ApplyTicketSpend(rows, ticketSpend, f.split[agentlog.SevenDay].Fit.Factor)
	applyViewState(rows, f.params)
	return rows, nil
}

func scopeGroups(rows []Row, params Params, project store.Project) []Group {
	groups := FilterGroupsByFeature(FilterGroupsByRepo(groupRows(rows), params.Repo), params.Feature)
	if project.Name != "" {
		groups = FilterGroupsByProject(groups, project.Repos)
	}
	return groups
}

func (r *Reader) Chrome(ctx context.Context, now time.Time, params Params) (Chrome, error) {
	f, err := r.loadFrame(ctx, now, params)
	if err != nil {
		return Chrome{}, fmt.Errorf("load frame: %w", err)
	}
	return f.chrome, nil
}
func projectMarks(repos []store.Repo) map[string]viewkit.ProjectMark {
	marks := make(map[string]viewkit.ProjectMark, len(repos))
	for _, repo := range repos {
		if repo.Project != "" {
			marks[repo.Name] = viewkit.ProjectMark{Name: repo.Project, Hue: repo.Hue}
		}
	}
	return marks
}

func refusedRepos(repos []store.Repo) []RefusedRepo {
	var refused []RefusedRepo
	for _, repo := range repos {
		if repo.Phase == plan.RepoRefused {
			refused = append(refused, RefusedRepo{Name: repo.Name, Reason: repo.Refusal, Path: RepoPath(repo.Name)})
		}
	}
	return refused
}

func (r *Reader) buildChrome(f frame) Chrome {
	params, now := f.params, f.now
	obs, observed, lastErr, gauges, split := f.in.Obs, f.in.Observed, f.lastErr, f.gauges, f.split
	c := Chrome{
		Observe:      Age{Age: "never"},
		ObserveStale: true,
		Gauges:       deriveGauges(gauges, split, now),
		PageTitle:    appTitle,
		Keymap:       Keymap,
		Sidebar:      Sidebar{Width: sidebarInitial},
		RepoScope:    params.Repo,
		FeatureScope: params.Feature,
		Launch:       NavItem{Path: params.withScope("/launch"), Key: keyLaunch},
		Nav: []NavItem{
			{Label: "Factory", Path: params.withScope(factoryPath), Key: keyFactory, Icon: "zap"},
			{Label: "All tickets", Path: params.withScope(ticketsPath), Key: keyTickets, Icon: "inbox", Badge: "0"},
			{
				Label: "Insights", Key: keyInsights, Icon: "chart",
				Path: withQuery("/insights", Params{Feature: params.Feature, Project: params.Project}.Query()),
			},
			{Label: "Projects", Path: params.withScope("/repos"), Key: keyRepos, Icon: "repo"},
		},
	}
	c.setCurrent(keyTickets)
	if fiveHour := gauges[agentlog.FiveHour].Utilization; spend.Paused(fiveHour, r.spendLimit5h) {
		c.SpendPaused = option.Some(SpendPaused{Pct: spend.Pct(fiveHour), Limit: r.spendLimit5h})
	}
	if observed {
		c.Observe = relative(now, obs.ObservedAt)
		c.ObserveStale = now.Sub(obs.ObservedAt) >= observeStaleAfter(obs.TickInterval)
	}
	if lastErr.IsSome() && (!observed || lastErr.Unwrap().At.After(obs.ObservedAt)) {
		c.LastError = option.Some(TickError{Age: relative(now, lastErr.Unwrap().At), Message: lastErr.Unwrap().Message})
	}
	return c
}

func (r *Reader) gaugeSplit(ctx context.Context, now time.Time) (map[agentlog.Window]windowSplit, error) {
	fits, err := r.store.FitFactors(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("load fit factors: %w", err)
	}
	ccCost, err := r.store.CCCostUSD(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("load cc cost usd: %w", err)
	}
	split := make(map[agentlog.Window]windowSplit, len(fits))
	for window, fit := range fits {
		split[window] = windowSplit{Fit: fit, CCUSD: ccCost[window]}
	}
	return split, nil
}

func relative(now, then time.Time) Age {
	return Age{
		Age:   now.Sub(then).Round(time.Second).String() + " ago",
		Stamp: then.UTC().Format(time.RFC3339),
	}
}
