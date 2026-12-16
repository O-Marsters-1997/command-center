package view

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	memorysvc "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

const observeStaleFloor = 60 * time.Second

func observeStaleAfter(interval time.Duration) time.Duration {
	return max(observeStaleFloor, 2*interval)
}

type Board struct {
	Chrome           `tstype:",extends"`
	Groups           []Group                           `json:"groups"`
	Sections         []Section                         `json:"sections"`
	Columns          []Section                         `json:"columns"`
	Tabs             []FilterTab                       `json:"tabs"`
	Context          RowContext                        `json:"context"`
	BoardPath        string                            `json:"board_path"`
	BoardPollSeconds int                               `json:"board_poll_seconds"`
	Launched         option.Option[Age]                `json:"launched"`
	TicketCount      int                               `json:"ticket_count"`
	OpenCount        int                               `json:"open_count"`
	FeatureCount     int                               `json:"feature_count"`
	ProjectCount     int                               `json:"project_count"`
	WaveCount        int                               `json:"wave_count"`
	LaunchCount      int                               `json:"launch_count"`
	Preview          LaunchPreviewView                 `json:"preview"`
	Waves            []WaveView                        `json:"waves"`
	Sub              string                            `json:"sub"`
	Pct              int                               `json:"pct"`
	Facts            []viewkit.Figure                  `json:"facts"`
	Recent           []FeatureEvent                    `json:"recent"`
	Features         []FeatureProgress                 `json:"features"`
	WaveLine         string                            `json:"wave_line"`
	Empty            option.Option[viewkit.EmptyState] `json:"empty"`
	Done             option.Option[DoneTab]            `json:"done"`
	DoneLink         option.Option[DoneLink]           `json:"done_link"`
	Copy             BoardCopy                         `json:"copy"`

	in    derive.Input
	snap  derive.Snapshot
	repos []repos.Repo
	spent usage.Spend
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

func (r *Reader) readSessionRow(
	ctx context.Context, now time.Time, ref SessionRef,
) (Board, Row, option.Option[reconcile.SettledTicket], error) {
	none := option.None[reconcile.SettledTicket]()
	board, err := r.Board(ctx, now, Params{})
	if err != nil {
		return Board{}, Row{}, none, fmt.Errorf("load board: %w", err)
	}
	if row, ok := board.rowFor(ref); ok {
		return board, row, none, nil
	}
	url := "https://github.com/" + ref.Owner + "/" + ref.Name + "/issues/" + ref.N
	settled, err := r.reconcile.SettledTicket(ctx, url)
	if errors.Is(err, reconcile.ErrNotFound) {
		return Board{}, Row{}, none, ErrSessionNotFound
	}
	if err != nil {
		return Board{}, Row{}, none, fmt.Errorf("load settled ticket: %w", err)
	}
	return board, settledRow(settled), option.Some(settled), nil
}

func settledRow(s reconcile.SettledTicket) Row {
	state, stage := derive.Withdrawn, derive.StageNone
	if s.Outcome == reconcile.SettledMerged {
		state, stage = derive.PRMerged, derive.StageMerged
	}
	return Row{
		URL: s.URL, Ref: ticketRef(s.URL), Repo: s.Repo, Feature: s.Feature, Title: s.Title, Branch: s.Branch,
		State: state, Stage: stage, Label: state.Label(), Glyph: state.Glyph(),
		SessionPath: viewkit.SessionPath(s.URL),
	}
}

func (r *Reader) settledFeature(ctx context.Context, f frame, feature string) (string, error) {
	sc := settledScopeOf(f)
	if sc.none {
		return "", nil
	}
	features, err := r.reconcile.SettledFeatures(ctx, sc.repos)
	if err != nil {
		return "", fmt.Errorf("load settled features: %w", err)
	}
	if slices.Contains(features, feature) {
		return feature, nil
	}
	return "", nil
}

func (r *Reader) allSettledRows(ctx context.Context, f frame) ([]Row, error) {
	sc := settledScopeOf(f)
	sc.feature = f.params.Feature
	head, err := r.settled(ctx, sc, reconcile.SettledQuery{Limit: 1})
	if err != nil || head.Total == 0 {
		return nil, err
	}
	page, err := r.settled(ctx, sc, reconcile.SettledQuery{Limit: head.Total})
	if err != nil {
		return nil, err
	}
	return settledRowsOf(f, page.Tickets), nil
}

func (r *Reader) recentMergedRows(ctx context.Context, f frame, n int) ([]Row, error) {
	const pageSize = 50
	sc := settledScopeOf(f)
	sc.feature = f.params.Feature
	var merged []reconcile.SettledTicket
	for offset := 0; len(merged) < n; offset += pageSize {
		page, err := r.settled(ctx, sc, reconcile.SettledQuery{Limit: pageSize, Offset: offset})
		if err != nil {
			return nil, err
		}
		for _, s := range page.Tickets {
			if s.Outcome == reconcile.SettledMerged {
				merged = append(merged, s)
			}
		}
		if len(page.Tickets) < pageSize {
			break
		}
	}
	return settledRowsOf(f, merged[:min(n, len(merged))]), nil
}

func settledRowsOf(f frame, tickets []reconcile.SettledTicket) []Row {
	rows := make([]Row, len(tickets))
	for i, s := range tickets {
		row := settledRow(s)
		row.Project = f.projects[s.Repo].Name
		row.Updated = Age{Age: shortAge(f.now.Sub(s.SettledAt)), Stamp: s.SettledAt.UTC().Format(time.RFC3339)}
		rows[i] = row
	}
	applyViewState(rows, f.params)
	return rows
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
		found, err := ParseSessionRef(derive.TicketURL(r.URL))
		return err == nil && found == ref
	})
	if i < 0 {
		return Row{}, false
	}
	return rows[i], true
}

var ErrInvalidInput = apperr.Invalid("invalid request")

type Reader struct {
	reconcile        *reconcile.Module
	logs             harness.Logs
	board            *published.Board
	dataDir          string
	spendLimit5h     int
	boardPollSeconds int
	spend            *SpendCache
	insights         *insights.Module
	review           *review.Module
	usage            Spender
	memory           *memorysvc.Module
	repos            *repos.Module
	disk             *published.DiskReadings
	factory          *factory.Module
}

func (r *Reader) UseFactory(f *factory.Module) { r.factory = f }

func (r *Reader) UseDisk(d *published.DiskReadings) { r.disk = d }

func (r *Reader) UseInsights(m *insights.Module) { r.insights = m }

func (r *Reader) UseReview(m *review.Module) { r.review = m }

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
		Fit:      f.spent.Fits[spend.SevenDay],
		Limits:   deriveGauges(f.spent, f.now),
	}, nil
}

func rollupChecks(repos []repos.Repo, settings map[string]derive.RepoSettings) map[string][]string {
	rollups := make(map[string][]string, len(repos))
	for _, repo := range repos {
		rollups[repo.Name] = derive.DefaultRollupChecks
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

func NewReader(
	rec *reconcile.Module,
	logs harness.Logs,
	board *published.Board,
	spender Spender,
	mem *memorysvc.Module,
	repoSvc *repos.Module,
	dataDir string,
	settings ReaderSettings,
) *Reader {
	return &Reader{
		reconcile:        rec,
		logs:             logs,
		board:            board,
		usage:            spender,
		memory:           mem,
		repos:            repoSvc,
		dataDir:          dataDir,
		boardPollSeconds: settings.BoardPollSeconds,
		spendLimit5h:     settings.SpendLimit5h,
		spend:            NewSpendCache(logs),
	}
}

var ErrStarting = apperr.Unavailable("cc is starting")

func (r *Reader) published() (reconcile.Frame, error) {
	latest, ok := r.board.Latest()
	if !ok {
		return reconcile.Frame{}, ErrStarting
	}
	return latest.Frame, nil
}

func (r *Reader) FrameSeq() uint64 { return r.board.Seq() }

func (r *Reader) Snapshot() (derive.Snapshot, error) {
	f, err := r.published()
	return f.Snapshot, err
}

func (r *Reader) Board(ctx context.Context, now time.Time, params Params) (Board, error) {
	rawFeature := params.Feature
	f, err := r.loadFrame(ctx, now, params)
	if err != nil {
		return Board{}, fmt.Errorf("load frame: %w", err)
	}
	if f.params.Feature == "" && rawFeature != "" {
		if f.params.Feature, err = r.settledFeature(ctx, f, rawFeature); err != nil {
			return Board{}, err
		}
	}
	params = f.params
	rows, err := r.spentRows(ctx, f)
	if err != nil {
		return Board{}, err
	}
	if params.Feature != "" {
		settled, err := r.allSettledRows(ctx, f)
		if err != nil {
			return Board{}, err
		}
		rows = append(rows, settled...)
	}
	groups := scopeGroups(rows, params, f.project)
	setWaveDepths(groups)
	chrome := f.chrome
	chrome.FeatureScope = params.Feature
	chrome.titled(cmp.Or(params.Feature, f.project.Name, params.Repo, "Tickets"))
	scoped := rowsIn(groups)
	chrome.Crumbs = []Crumb{{Label: "All tickets"}}
	if params.Feature != "" {
		chrome.Crumbs = featureCrumbs(scoped, params.Feature)
	}
	sections := slices.DeleteFunc(Sectioned(scoped), func(s Section) bool { return s.Key == SectionDone })
	launch, err := launchConsole(f, "No tickets yet")
	if err != nil {
		return Board{}, fmt.Errorf("build empty state: %w", err)
	}
	done, err := r.doneView(ctx, f, rawFeature, openCount(scoped), launch)
	if err != nil {
		return Board{}, err
	}
	empty := done.empty
	chrome.LaunchInPage = empty.IsSome() && empty.Unwrap().Kind != viewkit.EmptyFiltered
	if empty.IsNone() && done.tab.IsNone() && len(f.rows) > 0 && shownRows(filterSections(sections, params.Filter)) == 0 {
		empty = filteredConsole(params)
	}
	blocking := make(map[derive.TicketURL][]derive.TicketURL, len(scoped))
	for _, row := range scoped {
		blocking[derive.TicketURL(row.URL)] = derive.TicketURLs(row.BlockedBy)
	}
	launched := option.None[Age]()
	if params.Feature != "" {
		at, err := r.reconcile.FeatureFirstLaunch(ctx, params.Feature)
		switch {
		case err == nil:
			launched = option.Some(relative(now, at))
		case !errors.Is(err, reconcile.ErrNotFound):
			return Board{}, fmt.Errorf("load feature first launch: %w", err)
		}
	}
	context := ContextFeature
	if params.Feature != "" {
		context = ContextRepo
	}
	var launchable []derive.TicketURL
	for _, row := range scoped {
		if row.Launchable {
			launchable = append(launchable, derive.TicketURL(row.URL))
		}
	}
	waves := []WaveView{}
	if params.Feature != "" {
		waves = waveViews(derive.Waves(params.Feature, f.snap), scoped)
	}
	merged := 0
	for _, row := range scoped {
		if row.State == derive.PRMerged {
			merged++
		}
	}
	pct := 0
	if len(scoped) > 0 {
		pct = merged * 100 / len(scoped)
	}
	recent := []FeatureEvent{}
	features := []FeatureProgress{}
	columns := []Section{}
	facts := []viewkit.Figure{
		{Label: "Tickets", Value: strconv.Itoa(len(scoped))},
		{Label: "Waves", Value: strconv.Itoa(derive.WaveCount(blocking))},
		{Label: "Merged", Value: strconv.Itoa(merged)},
	}
	if params.Feature != "" {
		columns = Columns(scoped)
		ticketSpend, err := r.reconcile.BoardTicketSpend(ctx, params.Repo, params.Feature)
		if err != nil {
			return Board{}, fmt.Errorf("load feature spend: %w", err)
		}
		total := 0.0
		for _, row := range scoped {
			total += ticketSpend[row.URL].TotalUSD()
		}
		facts = append(facts, viewkit.Figure{Label: "Spent", Value: dollars(total)})
		features = featureChoices(homeFeatures(rows, f.snap), params.Feature, merged, pct, len(scoped))
		recent = featureRecent(f.history, f.in.Runs, scoped, now)
	}
	featureCount := distinctCount(scoped, func(r Row) string { return r.Feature })
	return Board{
		Recent:           recent,
		Features:         features,
		WaveLine:         waveLine(waves),
		Empty:            empty,
		Waves:            waves,
		Sub:              fmt.Sprintf("%d of %d merged", merged, len(scoped)),
		Pct:              pct,
		Facts:            facts,
		Context:          context,
		Launched:         launched,
		TicketCount:      len(scoped),
		OpenCount:        openCount(scoped),
		FeatureCount:     featureCount,
		ProjectCount:     distinctCount(scoped, func(r Row) string { return r.Project }),
		WaveCount:        derive.WaveCount(blocking),
		LaunchCount:      len(launchable),
		Preview:          launchPreviewView(f.snap, launchable, f.spent, f.now),
		Chrome:           chrome,
		Copy:             boardCopy(openCount(scoped), featureCount, len(scoped), chrome.RepoScope != ""),
		Groups:           groups,
		Sections:         filterSections(sections, params.Filter),
		Columns:          columns,
		Tabs:             filterTabs(sections, params, done.total),
		Done:             done.tab,
		DoneLink:         done.link,
		BoardPath:        params.BoardPath(),
		BoardPollSeconds: r.boardPollSeconds,
		in:               f.in,
		snap:             f.snap,
		repos:            f.repos,
		spent:            f.spent,
	}, nil
}

func featureChoices(all []FeatureProgress, current string, merged, pct, total int) []FeatureProgress {
	if slices.ContainsFunc(all, func(p FeatureProgress) bool { return p.Name == current }) {
		return all
	}
	here := FeatureProgress{
		Name: current, Path: FeaturePath(current), Pct: pct,
		Line: fmt.Sprintf("%d of %d merged", merged, total),
	}
	out := append(all, here)
	slices.SortFunc(out, func(a, b FeatureProgress) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

func waveLine(waves []WaveView) string {
	if len(waves) == 0 {
		return ""
	}
	at := slices.IndexFunc(waves, func(w WaveView) bool { return w.Glyph != derive.GlyphDone })
	if at < 0 {
		at = len(waves) - 1
	}
	return fmt.Sprintf("Wave %d of %d", at+1, len(waves))
}

func (r *Reader) spentRows(ctx context.Context, f frame) ([]Row, error) {
	ticketSpend, err := r.reconcile.BoardTicketSpend(ctx, f.params.Repo, f.params.Feature)
	if err != nil {
		return nil, fmt.Errorf("load board ticket spend: %w", err)
	}
	rows := slices.Clone(f.rows)
	if err := applySpend(rows, r.spend); err != nil {
		return nil, fmt.Errorf("apply spend: %w", err)
	}
	ApplyTicketSpend(rows, ticketSpend, f.spent.Fits[spend.SevenDay].Factor)
	applyViewState(rows, f.params)
	return rows, nil
}

func scopeGroups(rows []Row, params Params, project repos.Project) []Group {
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
func projectMarks(repos []repos.Repo) map[string]viewkit.ProjectMark {
	marks := make(map[string]viewkit.ProjectMark, len(repos))
	for _, repo := range repos {
		if repo.Project != "" {
			marks[repo.Name] = viewkit.ProjectMark{Name: repo.Project}
		}
	}
	return marks
}

func refusedRepos(repos []repos.Repo) []RefusedRepo {
	var refused []RefusedRepo
	for _, repo := range repos {
		if repo.Phase == derive.RepoRefused {
			refused = append(refused, RefusedRepo{Name: repo.Name, Reason: repo.Refusal, Path: RepoPath(repo.Name)})
		}
	}
	return refused
}

func (r *Reader) Limits(ctx context.Context, now time.Time) ([]Limit, error) {
	spent, err := r.usage.Spend(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("load usage spend: %w", err)
	}
	return deriveLimits(spent, now), nil
}

func (r *Reader) buildChrome(f frame) Chrome {
	params, now := f.params, f.now
	obs, observed, lastErr := f.in.Obs, f.in.Observed, f.lastErr
	c := Chrome{
		Observe:      Age{Age: "never"},
		ObserveStale: true,
		Limits:       deriveLimits(f.spent, now),
		PageTitle:    appTitle,
		Keymap:       Keymap,
		RepoScope:    params.Repo,
		FeatureScope: params.Feature,
		Nav: []NavItem{
			{Label: "Home", Path: params.withScope("/"), Key: keyHome, Icon: "home"},
			{Label: "Factory", Path: params.withScope(factoryPath), Key: keyFactory, Icon: "factory"},
			{Label: "Tickets", Path: params.withScope(ticketsPath), Key: keyTickets, Icon: "ticket", Badge: "0"},
			{
				Label: "Insights", Key: keyInsights, Icon: "chart",
				Path: withQuery("/insights", Params{Feature: params.Feature, Project: params.Project}.Query()),
			},
			{Label: "Projects", Path: params.withScope("/repos"), Key: keyRepos, Icon: "repo"},
		},
	}
	c.setCurrent(keyTickets)
	if fiveHour := f.spent.Readings[spend.FiveHour].Utilization; spend.Paused(fiveHour, f.spendLimit5h) {
		c.SpendPaused = option.Some(SpendPaused{Pct: spend.Pct(fiveHour), Limit: f.spendLimit5h})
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

func relative(now, then time.Time) Age {
	return Age{
		Age:   now.Sub(then).Round(time.Second).String() + " ago",
		Stamp: then.UTC().Format(time.RFC3339),
	}
}
