package demo

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
)

const ciCheck = "CI"

const (
	ciPass = "pass"
	ciFail = "fail"
	ciHang = "hang"
)

type pullRequest struct {
	issue    issue
	number   int
	draft    bool
	state    gh.PRState
	baseRef  string
	openedAt time.Time
	mergedAt time.Time

	headOid  string
	runs     int
	runStart time.Time
	collided bool
}

func (pr *pullRequest) ciOutcome() string {
	seq := pr.issue.CI
	if len(seq) == 0 {
		return ciPass
	}
	return seq[min(pr.runs, len(seq))-1]
}

func (pr *pullRequest) startRun(now time.Time) {
	pr.runs++
	pr.runStart = now
}

func (pr *pullRequest) running(now time.Time) bool {
	return pr.ciOutcome() == ciHang || now.Before(pr.runStart.Add(pr.issue.CIAfter))
}

func (pr *pullRequest) compatOutcome() string {
	if pr.issue.CompatFails && pr.runs < 2 {
		return ciFail
	}
	return ciPass
}

func (pr *pullRequest) greenAt(now time.Time) bool {
	return !pr.running(now) && pr.ciOutcome() == ciPass && pr.compatOutcome() == ciPass
}

func (pr *pullRequest) checks(now time.Time, repo *sandboxRepo) map[string]gh.CheckState {
	checks := map[string]gh.CheckState{ciCheck: pr.check(now, repo.scenarioName, ciCheck, pr.ciOutcome())}
	if repo.compatCheck != "" {
		checks[repo.compatCheck] = pr.check(now, repo.scenarioName, repo.compatCheck, pr.compatOutcome())
	}
	return checks
}

func (pr *pullRequest) check(now time.Time, repo, name, outcome string) gh.CheckState {
	state := gh.CheckState{
		Name: name, StartedAt: pr.runStart,
		DetailsURL: fmt.Sprintf("https://github.com/%s/actions/runs/%d/job/1", repo, pr.number),
	}
	switch {
	case pr.running(now):
		state.Status = "IN_PROGRESS"
	case outcome == ciPass:
		state.Status, state.Conclusion = "COMPLETED", "SUCCESS"
		state.CompletedAt = pr.runStart.Add(pr.issue.CIAfter)
	default:
		state.Status, state.Conclusion = "COMPLETED", "FAILURE"
		state.CompletedAt = pr.runStart.Add(pr.issue.CIAfter)
	}
	return state
}

// Forge simulates pull requests and CI against real Git origins.
type Forge struct {
	clock  loop.Clock
	sb     *Sandbox
	issues []issue

	mu   sync.Mutex
	prs  map[string]*pullRequest
	next int
}

func newForge(clock loop.Clock, sb *Sandbox, issues []issue) *Forge {
	return &Forge{clock: clock, sb: sb, issues: issues, prs: map[string]*pullRequest{}}
}

func prKey(repo *sandboxRepo, branch string) string { return repo.origin + "\x00" + branch }

func (f *Forge) issueFor(repo *sandboxRepo, branch string) (issue, bool) {
	for _, i := range f.issues {
		if i.repo == repo && i.branch == branch {
			return i, true
		}
	}
	return issue{}, false
}

// Advance applies due main commits and merges eligible pull requests.
func (f *Forge) Advance(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.clock.Now()
	prs := slices.SortedFunc(maps.Values(f.prs), func(a, b *pullRequest) int { return cmp.Compare(a.number, b.number) })
	for _, pr := range prs {
		if pr.state != gh.Open {
			continue
		}
		if pr.issue.Result == resultConflict && !pr.collided && !now.Before(pr.openedAt.Add(pr.issue.MergeAfter/2)) {
			pr.collided = true
			if err := f.collide(ctx, pr); err != nil {
				return fmt.Errorf("collide pull request %d: %w", pr.number, err)
			}
			continue
		}
		if pr.draft || now.Before(pr.openedAt.Add(pr.issue.MergeAfter)) || !pr.greenAt(now) {
			continue
		}
		err := pr.issue.repo.squashMerge(ctx, pr.issue.branch, pr.issue.Title)
		if errors.Is(err, errMergeConflict) {
			continue
		}
		if err != nil {
			return fmt.Errorf("squash merge %s: %w", pr.issue.branch, err)
		}
		pr.state = gh.Merged
		pr.mergedAt = now
	}
	return nil
}

func (f *Forge) collide(ctx context.Context, pr *pullRequest) error {
	files := make(map[string]string, len(pr.issue.Files))
	for name := range pr.issue.Files {
		files[name] = "package main // landed on main\n"
	}
	if err := f.sb.LandOnMain(ctx, pr.issue.Repo, files); err != nil {
		return fmt.Errorf("land on main in %s: %w", pr.issue.Repo, err)
	}
	return nil
}

func (f *Forge) List(ctx context.Context, repoPath string, tracked []string) (gh.Snapshot, error) {
	repo, err := f.sb.repoFor(ctx, repoPath)
	if err != nil {
		return gh.Snapshot{}, fmt.Errorf("find repo for %s: %w", repoPath, err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.clock.Now()
	byBranch := make(map[string]gh.PR, len(tracked))
	for _, branch := range tracked {
		pr, ok := f.prs[prKey(repo, branch)]
		if !ok {
			continue
		}
		headOid, err := git(ctx, repo.origin, "rev-parse", "refs/heads/"+branch)
		if err != nil {
			return gh.Snapshot{}, fmt.Errorf("resolve head of %s: %w", branch, err)
		}
		if pr.headOid != "" && pr.headOid != headOid {
			pr.startRun(now)
		}
		pr.headOid = headOid
		byBranch[branch] = gh.PR{
			Number: pr.number, HeadRef: branch, HeadOid: headOid, BaseRef: pr.baseRef,
			IsDraft: pr.draft, State: pr.state, MergedAt: pr.mergedAt,
			Checks: pr.checks(now, repo),
		}
	}
	return gh.Snapshot{ByBranch: byBranch}, nil
}

func (f *Forge) IssueTitles(ctx context.Context, repoPath string) (map[string]string, error) {
	repo, err := f.sb.repoFor(ctx, repoPath)
	if err != nil {
		return nil, fmt.Errorf("find repo for %s: %w", repoPath, err)
	}
	titles := map[string]string{}
	for _, i := range f.issues {
		if i.repo == repo {
			titles[i.url] = i.Title
		}
	}
	return titles, nil
}

func (f *Forge) CreatePR(ctx context.Context, worktreePath string, req gh.CreatePR) (gh.PR, error) {
	repo, err := f.sb.repoFor(ctx, worktreePath)
	if err != nil {
		return gh.PR{}, fmt.Errorf("find repo for %s: %w", worktreePath, err)
	}
	branch, err := git(ctx, worktreePath, "branch", "--show-current")
	if err != nil {
		return gh.PR{}, fmt.Errorf("read current branch of %s: %w", worktreePath, err)
	}
	is, ok := f.issueFor(repo, branch)
	if !ok {
		return gh.PR{}, fmt.Errorf("no scenario ticket owns branch %s", branch)
	}
	headOid, err := git(ctx, repo.origin, "rev-parse", "refs/heads/"+branch)
	if err != nil {
		return gh.PR{}, fmt.Errorf("resolve head of %s: %w", branch, err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	now := f.clock.Now()
	pr := &pullRequest{
		issue: is, number: f.next, draft: req.Draft, state: gh.Open, baseRef: req.Base, openedAt: now, headOid: headOid,
	}
	pr.startRun(now)
	f.prs[prKey(repo, branch)] = pr
	return gh.PR{
		Number: pr.number, HeadRef: branch, BaseRef: req.Base, IsDraft: req.Draft, State: gh.Open, Title: req.Title,
	}, nil
}

func (f *Forge) Ready(ctx context.Context, repoPath, branch string) error {
	return f.update(ctx, repoPath, branch, func(pr *pullRequest) { pr.draft = false })
}

func (f *Forge) Comment(_ context.Context, _, _, _ string) error { return nil }

func (f *Forge) EditPR(_ context.Context, _ string, _ int, _ string, _ []string) error { return nil }

func (f *Forge) Edit(ctx context.Context, repoPath, branch, base string) error {
	return f.update(ctx, repoPath, branch, func(pr *pullRequest) { pr.baseRef = base })
}

func (f *Forge) update(ctx context.Context, repoPath, branch string, change func(*pullRequest)) error {
	repo, err := f.sb.repoFor(ctx, repoPath)
	if err != nil {
		return fmt.Errorf("find repo for %s: %w", repoPath, err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	pr, ok := f.prs[prKey(repo, branch)]
	if !ok {
		return fmt.Errorf("no pull request for %s", branch)
	}
	change(pr)
	return nil
}

func (*Forge) CloseIssue(context.Context, string, string) error { return nil }

func (*Forge) FailedLog(context.Context, string, string) (string, error) {
	return "demo: no CI log\n", nil
}

func (*Forge) Attempt(context.Context, string, string) (int, error) { return 2, nil }

func (*Forge) Rerun(context.Context, string, string) error { return nil }

var _ gh.Forge = (*Forge)(nil)
