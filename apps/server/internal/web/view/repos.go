package view

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type ImportOffer struct {
	Feature  string `json:"feature"`
	Imported bool   `json:"imported"`
	Tickets  int    `json:"tickets"`
}

type ImportState string

const (
	ImportAvailable ImportState = "available"
	ImportRunning   ImportState = "running"
	ImportDone      ImportState = "done"
)

type FeatureOffer struct {
	Feature    string      `json:"feature"`
	State      ImportState `json:"state"`
	Tickets    int         `json:"tickets"`
	Ready      int         `json:"ready"`
	Repo       string      `json:"repo"`
	Path       string      `json:"path"`
	OtherRepos []string    `json:"other_repos"`
}

type ImportError struct {
	Age     string `json:"-"`
	At      string `json:"at"`
	Feature string `json:"feature"`
	Repo    string `json:"repo"`
	Message string `json:"message"`
}

type RepoRow struct {
	FullName      string                    `json:"full_name"`
	Tracked       bool                      `json:"tracked"`
	Path          string                    `json:"path"`
	RefusedBranch string                    `json:"refused_branch"`
	Project       string                    `json:"project"`
	Glyph         derive.GlyphWord          `json:"glyph"`
	Status        string                    `json:"status"`
	OpenTickets   int                       `json:"open_tickets"`
	Count         string                    `json:"count"`
	Base          string                    `json:"base"`
	Worktrees     int                       `json:"worktrees"`
	Synced        string                    `json:"synced"`
	Badge         string                    `json:"badge"`
	Action        option.Option[RepoAction] `json:"action"`
	Steps         []CheckStep               `json:"steps"`
	Offers        []FeatureOffer            `json:"offers"`
}

type RepoAction struct {
	Label  string `json:"label"`
	Path   string `json:"path"`
	Queued bool   `json:"queued"`
}

type ReposPage struct {
	ProjectsPane    `tstype:",extends"`
	Summary         string                            `json:"summary"`
	LastImportError option.Option[ImportError]        `json:"last_import_error"`
	Empty           option.Option[viewkit.EmptyState] `json:"empty"`
}

type RepoGroup struct {
	Scope   ScopeEntry `json:"scope"`
	Anchor  string     `json:"anchor"`
	Count   int        `json:"count"`
	Tickets int        `json:"tickets"`
	Running int        `json:"running"`
	Rows    []RepoRow  `json:"rows"`
}

type NewProjectForm struct {
	Repos []string `json:"repos"`
}

type ShippedToggle struct {
	On     bool   `json:"on"`
	Hidden int    `json:"hidden"`
	Path   string `json:"path"`
}

type ProjectsPane struct {
	Groups     []RepoGroup           `json:"groups"`
	Shipped    ShippedToggle         `json:"shipped"`
	Projects   []viewkit.ProjectMark `json:"projects"`
	NewProject NewProjectForm        `json:"new_project"`
}

type RepoSearch struct {
	Query       string    `json:"query"`
	Rows        []RepoRow `json:"rows"`
	SearchError string    `json:"search_error"`
}

type WorktreeRow struct {
	Path    string           `json:"path"`
	Ref     string           `json:"ref"`
	Glyph   derive.GlyphWord `json:"glyph"`
	Size    string           `json:"size"`
	Age     string           `json:"age"`
	Session string           `json:"session"`
}

type Setting struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Mono  bool   `json:"mono"`
}

type RepoPage struct {
	Title           string                     `json:"title"`
	Remote          string                     `json:"remote"`
	Known           bool                       `json:"known"`
	Ready           bool                       `json:"ready"`
	Banner          Banner                     `json:"banner"`
	Project         viewkit.ProjectMark        `json:"project"`
	Glyph           derive.GlyphWord           `json:"glyph"`
	Status          string                     `json:"status"`
	KPIs            []viewkit.Figure           `json:"kpis"`
	Checks          []CheckStep                `json:"checks"`
	Worktrees       []WorktreeRow              `json:"worktrees"`
	Protected       []string                   `json:"protected"`
	Settings        []Setting                  `json:"settings"`
	Offers          []FeatureOffer             `json:"offers"`
	RemoveRisk      Confirm                    `json:"remove_risk"`
	LastImportError option.Option[ImportError] `json:"last_import_error"`
	Tickets         Board                      `json:"tickets"`
}

func (p RepoPage) Path() string { return RepoPath(p.Title) }

func RepoPath(fullName string) string {
	return "/repos/" + fullName
}

func trackedRow(r repos.Repo, open int) RepoRow {
	state := bannerState(r)
	glyph, _ := bannerWords(state, r)
	steps := checkSteps(state, r)
	return RepoRow{
		FullName: r.Name, Tracked: true, Path: RepoPath(r.Name), Project: r.Project,
		Glyph: glyph, Status: repoStatus(state, steps), OpenTickets: open, Count: repoCount(glyph, open),
		Badge: repoBadge(state), Base: r.DefaultBranch,
	}
}

func repoAction(r repos.Repo, queued bool) option.Option[RepoAction] {
	var label string
	switch r.Phase {
	case derive.RepoReady:
		label = "Refresh"
	case derive.RepoRefused:
		label = "Check again"
	case derive.RepoPhaseUnknown, derive.RepoCloning:
		return option.None[RepoAction]()
	}
	action := RepoAction{Label: label, Path: "/api" + RepoPath(r.Name) + "/refresh", Queued: queued}
	if queued {
		action.Label = label + " queued"
	}
	return option.Some(action)
}

func repoCount(glyph derive.GlyphWord, open int) string {
	switch {
	case glyph == derive.GlyphDone && open > 0:
		return strconv.Itoa(open) + " open"
	case glyph == derive.GlyphDone:
		return "No open tickets"
	case glyph == derive.GlyphFailed:
		return "Refused"
	}
	return "Checking"
}

func repoBadge(state BannerState) string {
	switch state {
	case BannerReady:
		return "Ready"
	case BannerRefused:
		return "Refused"
	case BannerUnknown, BannerUntracked, BannerCloning:
	}
	return "Checking"
}

func repoStatus(state BannerState, steps []CheckStep) string {
	switch state {
	case BannerReady:
		return "Checks passed"
	case BannerRefused:
		if i := slices.IndexFunc(steps, func(s CheckStep) bool { return s.Glyph == derive.GlyphFailed }); i >= 0 {
			return "Failed: " + steps[i].Label
		}
		return "Failed: checks"
	case BannerUnknown, BannerUntracked, BannerCloning:
	}
	return "Checking the repo on GitHub…"
}

func openByRepo(rows []Row) map[string]int {
	open := make(map[string]int)
	for _, row := range rows {
		if derive.OpenGlyph(row.Glyph) {
			open[row.Repo]++
		}
	}
	return open
}

func knownRepo(tracked []repos.Repo, scope string) (repos.Repo, bool) {
	for _, repo := range tracked {
		if scope != "" && strings.EqualFold(repo.Name, scope) {
			return repo, true
		}
	}
	return repos.Repo{}, false
}

func (r *Reader) Repos(
	ctx context.Context, now time.Time, shipped bool, offers map[string][]ImportOffer,
) (ReposPage, error) {
	f, err := r.loadFrame(ctx, now, Params{})
	if err != nil {
		return ReposPage{}, fmt.Errorf("load frame: %w", err)
	}
	importErr, err := r.importError(ctx, now)
	if err != nil {
		return ReposPage{}, fmt.Errorf("import error: %w", err)
	}
	pane, err := r.projectsPane(ctx, f, shipped, offers)
	if err != nil {
		return ReposPage{}, err
	}
	page := ReposPage{ProjectsPane: pane, Summary: reposSummary(pane.Groups), LastImportError: importErr}
	if len(pane.Groups) == 0 && pane.Shipped.Hidden == 0 {
		page.Empty = reposConsole()
	}
	return page, nil
}

func reposSummary(groups []RepoGroup) string {
	var repoCount, refused, syncing int
	for _, g := range groups {
		repoCount += len(g.Rows)
		for _, row := range g.Rows {
			switch row.Glyph {
			case derive.GlyphFailed:
				refused++
			case derive.GlyphRunning:
				syncing++
			}
		}
	}
	parts := []string{counted(repoCount, "repo", "repos")}
	if refused > 0 {
		parts = append(parts, fmt.Sprintf("%d refused", refused))
	}
	if syncing > 0 {
		parts = append(parts, fmt.Sprintf("%d syncing", syncing))
	}
	return strings.Join(parts, " · ")
}

func (r *Reader) projectsPane(
	ctx context.Context, f frame, shipped bool, offers map[string][]ImportOffer,
) (ProjectsPane, error) {
	intents, err := r.reconcile.PendingIntents(ctx, derive.VerbImport)
	if err != nil {
		return ProjectsPane{}, fmt.Errorf("load pending imports: %w", err)
	}
	refreshing, err := r.reconcile.PendingIntents(ctx, derive.VerbRefreshRepo)
	if err != nil {
		return ProjectsPane{}, fmt.Errorf("load pending repo refreshes: %w", err)
	}
	refreshQueued := make(map[string]bool, len(refreshing))
	for _, intent := range refreshing {
		refreshQueued[strings.ToLower(string(intent.Ticket))] = true
	}
	pane := ProjectsPane{Groups: repoGroups(f, intents, refreshQueued, offers)}
	pane.Shipped = ShippedToggle{On: shipped, Path: withQuery("/repos", Params{Shipped: !shipped}.Query())}
	if !shipped {
		pane.Groups, pane.Shipped.Hidden = hideShipped(f, pane.Groups)
	}
	for _, p := range f.projectList {
		pane.Projects = append(pane.Projects, viewkit.ProjectMark{Name: p.Name})
	}
	for _, repo := range f.repos {
		pane.NewProject.Repos = append(pane.NewProject.Repos, repo.Name)
	}
	slices.Sort(pane.NewProject.Repos)
	return pane, nil
}

func repoGroups(
	f frame, intents []derive.Intent, refreshQueued map[string]bool, offers map[string][]ImportOffer,
) []RepoGroup {
	open := openByRepo(f.rows)
	running := make(map[string]int)
	for _, row := range f.rows {
		if row.Glyph == derive.GlyphRunning {
			running[row.Repo]++
		}
	}
	worktrees := make(map[string]int)
	for ref := range f.in.Obs.Worktrees {
		worktrees[ref.Repo]++
	}
	byName := make(map[string]repos.Repo, len(f.repos))
	var loose []string
	for _, repo := range f.repos {
		byName[repo.Name] = repo
		if repo.Project == "" {
			loose = append(loose, repo.Name)
		}
	}
	slices.Sort(loose)
	var groups []RepoGroup
	add := func(scope ScopeEntry, members []string) {
		group := RepoGroup{Scope: scope, Anchor: "p-" + scope.Value, Count: len(members)}
		for _, name := range members {
			row := trackedRow(byName[name], open[name])
			row.Worktrees = worktrees[name]
			row.Action = repoAction(byName[name], refreshQueued[strings.ToLower(name)])
			row.Synced = "never"
			if at := byName[name].SettingsReadAt; !at.IsZero() {
				row.Synced = relative(f.now, at).Age
			}
			group.Tickets += open[name]
			group.Running += running[name]
			if byName[name].Phase == derive.RepoReady {
				row.Offers = featureOffers(f, byName[name], offers, intents)
			}
			group.Rows = append(group.Rows, row)
		}
		groups = append(groups, group)
	}
	for _, scope := range ScopeList(f.projectList, nil) {
		i := slices.IndexFunc(f.projectList, func(p repos.Project) bool { return p.Name == scope.Value })
		add(scope, f.projectList[i].Repos)
	}
	if len(loose) > 0 {
		add(ScopeEntry{Label: "No project", Kind: ScopeRepo}, loose)
	}
	return groups
}

func hideShipped(f frame, groups []RepoGroup) ([]RepoGroup, int) {
	hidden := 0
	kept := make([]RepoGroup, 0, len(groups))
	for _, group := range groups {
		quiet := group.Scope.Kind == ScopeProject && len(group.Rows) > 0
		settled := false
		for i, row := range group.Rows {
			group.Rows[i].Offers = slices.DeleteFunc(row.Offers, func(o FeatureOffer) bool {
				gone := featureShipped(f.rows, row.FullName, o.Feature)
				if gone {
					hidden++
				}
				return gone
			})
			quiet = quiet && row.Glyph == derive.GlyphDone && row.OpenTickets == 0 && len(group.Rows[i].Offers) == 0
			settled = settled || slices.ContainsFunc(f.rows, func(r Row) bool {
				return r.Repo == row.FullName && r.Glyph == derive.GlyphDone
			})
		}
		if quiet && settled {
			hidden++
			continue
		}
		kept = append(kept, group)
	}
	return kept, hidden
}

func featureShipped(rows []Row, repo, feature string) bool {
	found := false
	for _, row := range rows {
		if row.Repo != repo || row.Feature != feature {
			continue
		}
		if row.Glyph != derive.GlyphDone {
			return false
		}
		found = true
	}
	return found
}

const maxSearchHits = 6

func featureOffers(
	f frame, repo repos.Repo, all map[string][]ImportOffer, intents []derive.Intent,
) []FeatureOffer {
	offers := make([]FeatureOffer, 0, len(all[repo.Name]))
	for _, in := range all[repo.Name] {
		offer := FeatureOffer{
			Feature: in.Feature, Tickets: in.Tickets, Repo: repo.Name, Path: FeatureLaunchPath(in.Feature),
			State: ImportAvailable,
		}
		if in.Imported {
			offer.State = ImportDone
		}
		if slices.ContainsFunc(intents, func(i derive.Intent) bool {
			return string(i.Ticket) == in.Feature && (i.Payload == "" || i.Payload == repo.Name)
		}) {
			offer.State = ImportRunning
		}
		for _, row := range f.rows {
			if row.Feature == in.Feature && row.Repo == repo.Name && row.Glyph == derive.GlyphReady {
				offer.Ready++
			}
		}
		for other, theirs := range all {
			if other != repo.Name && slices.ContainsFunc(theirs, func(o ImportOffer) bool { return o.Feature == in.Feature }) {
				offer.OtherRepos = append(offer.OtherRepos, other)
			}
		}
		slices.Sort(offer.OtherRepos)
		offers = append(offers, offer)
	}
	return offers
}

func (r *Reader) SearchRepos(ctx context.Context, query string, pushable []gh.RepoSummary) ([]RepoRow, error) {
	tracked, err := r.repos.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("load repos: %w", err)
	}
	q := strings.ToLower(strings.TrimSpace(query))
	rows := make([]RepoRow, 0, len(tracked))
	for _, repo := range tracked {
		if strings.Contains(strings.ToLower(repo.Name), q) {
			rows = append(rows, trackedRow(repo, 0))
		}
	}
	if q == "" {
		return rows, nil
	}
	var untracked []RepoRow
	for _, p := range pushable {
		if !strings.Contains(strings.ToLower(p.FullName), q) || tracks(tracked, p) {
			continue
		}
		row := RepoRow{FullName: p.FullName, Path: RepoPath(p.FullName)}
		if p.DefaultBranch != derive.DefaultBaseBranch {
			row.RefusedBranch = p.DefaultBranch
		}
		untracked = append(untracked, row)
	}
	slices.SortFunc(untracked, func(a, b RepoRow) int { return strings.Compare(a.FullName, b.FullName) })
	rows = append(rows, untracked...)
	return rows[:min(len(rows), maxSearchHits)], nil
}

func tracks(tracked []repos.Repo, p gh.RepoSummary) bool {
	return slices.ContainsFunc(tracked, func(repo repos.Repo) bool {
		return strings.EqualFold(repo.Name, p.FullName) || git.SameRemote(repo.Remote, p.SSHURL)
	})
}

func (r *Reader) RepoPage(
	ctx context.Context, now time.Time, scope string, offers map[string][]ImportOffer,
) (RepoPage, error) {
	board, err := r.Board(ctx, now, ParseParams(url.Values{"repo": {scope}}))
	if err != nil {
		return RepoPage{}, fmt.Errorf("load board: %w", err)
	}
	page := RepoPage{
		Title: scope, KPIs: []viewkit.Figure{}, Checks: []CheckStep{}, Worktrees: []WorktreeRow{},
		Protected: []string{}, Settings: []Setting{}, Offers: []FeatureOffer{},
	}
	pending, err := r.reconcile.TrackPending(ctx, scope)
	if err != nil {
		return RepoPage{}, fmt.Errorf("track pending: %w", err)
	}
	repo, known := knownRepo(board.repos, scope)
	page.Banner = bannerOf(scope, pending, repo, known)
	if !known {
		return page, nil
	}
	page.Title = repo.Name
	page.Remote = repo.Remote
	page.Known = true
	page.Ready = repo.Phase == derive.RepoReady
	page.Project = viewkit.ProjectMark{Name: repo.Project}
	page.LastImportError, err = r.importError(ctx, now)
	if err != nil {
		return RepoPage{}, fmt.Errorf("import error: %w", err)
	}
	page.Tickets = board
	if err := r.fillDetail(ctx, now, &page, repo, offers); err != nil {
		return RepoPage{}, err
	}
	return page, nil
}

func (r *Reader) importError(ctx context.Context, now time.Time) (option.Option[ImportError], error) {
	lastErr, failed, err := r.reconcile.LastImportError(ctx)
	if err != nil {
		return option.None[ImportError](), fmt.Errorf("load last import error: %w", err)
	}
	if !failed {
		return option.None[ImportError](), nil
	}
	return option.Some(ImportError{
		Age:     relative(now, lastErr.At).Age,
		At:      lastErr.At.UTC().Format(time.RFC3339),
		Feature: lastErr.Feature,
		Repo:    lastErr.Repo,
		Message: lastErr.Message,
	}), nil
}
