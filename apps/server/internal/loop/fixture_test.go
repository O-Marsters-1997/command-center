package loop_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/memorytest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/usagetest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

type noRepos struct{ repos.Store }

func (noRepos) Repos(context.Context) ([]repos.Repo, error) { return nil, nil }

func (noRepos) SetRepoState(context.Context, repos.Repo) error { return nil }

type lazyInsights struct {
	st   *storepkg.Store
	once sync.Once
	mod  *insights.Module
}

func (l *lazyInsights) Ticket(ctx context.Context, url string, week spend.Factor) (insights.TicketReport, error) {
	l.once.Do(func() { l.mod = insights.New(cctest.Pool(l.st), nil, nil, discardLog) })
	return l.mod.Ticket(ctx, url, week)
}

type noSpend struct{}

func (noSpend) Spend(context.Context, time.Time) (usage.Spend, error) { return usage.Spend{}, nil }

var testAt = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)

func openPRs(t *testing.T, forge *ghtest.Forge) map[string]gh.PR {
	t.Helper()
	snap, err := forge.List(t.Context(), "/repo", nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	return snap.ByBranch
}

type observeFn = func(context.Context) (derive.Observation, error)

func observer(st *storepkg.Store, forge gh.Forge, cfg config.Config) observeFn {
	observe := loop.NewObserver(reposOf(st), forge, cfg, slog.New(slog.DiscardHandler))
	return func(ctx context.Context) (derive.Observation, error) {
		in, err := reconcile.New(st, noSpend{}, cfg, reconciletest.BuiltinSource()).Load(ctx)
		if err != nil {
			return derive.Observation{}, err
		}
		return observe(ctx, in)
	}
}

func lift(observe observeFn) loop.ObserveFunc {
	return func(ctx context.Context, _ derive.Input) (derive.Observation, error) { return observe(ctx) }
}

func newLoop(
	st *storepkg.Store, observe observeFn, clock loop.Clock, cfg config.Config, ws config.Workspace,
	rn runner.Runner, opts ...loop.Option,
) *loop.Loop {
	return newLoopWithDeps(st, loop.Deps{
		Observe: lift(observe), Clock: clock, Config: cfg, Workspace: ws, Runner: rn,
	}, opts...)
}

type discardNotifier struct{}

func (discardNotifier) Notify(context.Context, string, string) error { return nil }

func newLoopWithDeps(st *storepkg.Store, deps loop.Deps, opts ...loop.Option) *loop.Loop {
	for _, opt := range opts {
		opt(&deps)
	}
	if deps.Harness == nil {
		deps.Harness = claude.Harness{
			Runner:      deps.Runner,
			Command:     deps.Config.AgentCommand,
			ProjectsDir: deps.Config.ClaudeProjectsDir,
			Now:         deps.Clock.Now,
		}
	}
	if deps.Logs == nil {
		deps.Logs = claude.Logs{}
	}
	observe := deps.Observe
	completeObserve := func(ctx context.Context, in derive.Input) (derive.Observation, error) {
		obs, err := observe(ctx, in)
		if err != nil {
			return obs, err
		}
		if obs.LocalTips == nil {
			obs.LocalTips = map[derive.BranchRef]derive.SHA{}
		}
		if obs.Runs == nil {
			obs.Runs = map[derive.TicketURL]derive.RunObservation{}
		}
		return obs, nil
	}
	if deps.Logger == nil {
		deps.Logger = discardLog
	}
	if deps.Usage == nil {
		deps.Usage = &usagetest.Recorder{}
	}
	if deps.Memory == nil {
		deps.Memory = &memorytest.Recorder{}
	}
	if deps.Repos == nil {
		deps.Repos = reposOf(st)
	}
	if deps.Reconcile == nil {
		deps.Reconcile = reconcile.New(st, usage.New(cctest.Pool(st), nil), deps.Config, reconciletest.BuiltinSource())
	}
	if deps.Insights == nil {
		deps.Insights = &lazyInsights{st: st}
	}
	if deps.Forge == nil {
		deps.Forge = &ghtest.Forge{}
	}
	if deps.Worktrees == nil {
		deps.Worktrees = git.Library{}
	}
	if deps.Notifier == nil {
		deps.Notifier = discardNotifier{}
	}
	if deps.Validate == nil {
		deps.Validate = repos.Validate
	}
	if deps.RemoteOf == nil {
		deps.RemoteOf = func(context.Context, string) (string, error) { return "", errNoRemote }
	}
	if deps.Board == nil {
		deps.Board = published.New(stream.Discard{})
	}
	deps.Board.Record(deps.Reconcile, deps.Notifier, deps.Logger)
	deps.Observe = completeObserve
	return loop.New(deps)
}

var errNoRemote = errors.New("remote lookup not stubbed")

func reposOf(st *storepkg.Store) *repos.Module {
	return repos.New(cctest.Pool(st), nil, nil, nil, nil)
}

type loopFixture struct {
	Store   *storepkg.Store
	Loop    *loop.Loop
	Fake    *runnertest.Runner
	Forge   *ghtest.Forge
	Cfg     config.Config
	WS      config.Workspace
	Root    string
	Tickets []storepkg.Ticket
}

type fixtureConfig struct {
	maxAgents  int
	spendLimit int
	cutFails   bool
	tickets    []storepkg.Ticket
	extraRepo  string
	publisher  stream.Publisher
	usage      loop.Usage
}

func withUsage(u loop.Usage) fixtureOption { return func(c *fixtureConfig) { c.usage = u } }

type fixtureOption func(*fixtureConfig)

func withMaxAgents(n int) fixtureOption { return func(c *fixtureConfig) { c.maxAgents = n } }

func withSpendLimit5h(limit int) fixtureOption {
	return func(c *fixtureConfig) { c.spendLimit = limit }
}

func withFailingCut() fixtureOption { return func(c *fixtureConfig) { c.cutFails = true } }

func withExtraRepo(name string) fixtureOption { return func(c *fixtureConfig) { c.extraRepo = name } }

func withPublisher(p stream.Publisher) fixtureOption {
	return func(c *fixtureConfig) { c.publisher = p }
}

func withTickets(tickets ...storepkg.Ticket) fixtureOption {
	return func(c *fixtureConfig) { c.tickets = tickets }
}

func sandboxTicket(n string) storepkg.Ticket {
	return storepkg.Ticket{URL: "sandbox://CC-" + n, Repo: "repo", Branch: "cc-" + n}
}

func newLoopFixture(t *testing.T, opts ...fixtureOption) *loopFixture {
	t.Helper()
	fc := fixtureConfig{maxAgents: 1, tickets: []storepkg.Ticket{sandboxTicket("1")}}
	for _, opt := range opts {
		opt(&fc)
	}

	root, _ := repoWithOrigin(t)

	cfg, ws := testConfigAndWorkspace(t, root, fc.maxAgents, []string{"true"})
	cfg.SpendLimit5h = fc.spendLimit
	if fc.extraRepo != "" {
		if err := os.Symlink(config.CheckoutPath(root, "repo"), config.CheckoutPath(root, fc.extraRepo)); err != nil {
			t.Fatalf("Symlink(%q): %v", fc.extraRepo, err)
		}
	}
	store := openStore(t)
	if err := store.UpsertTickets(t.Context(), fc.tickets); err != nil {
		t.Fatalf("UpsertTickets(%d tickets): %v", len(fc.tickets), err)
	}
	fake := &runnertest.Runner{}
	forge := &ghtest.Forge{}
	cut := loop.WithWorktrees(git.Library{})
	if fc.cutFails {
		cut = loop.WithWorktrees(failingCut{})
	}
	loopOpts := []loop.Option{loop.WithForge(forge), cut}
	if fc.publisher != nil {
		loopOpts = append(loopOpts, loop.WithPublisher(fc.publisher))
	}
	if fc.usage != nil {
		loopOpts = append(loopOpts, loop.WithUsage(fc.usage))
	}
	return &loopFixture{
		Store:   store,
		Loop:    newLoop(store, noOpObserve, fixedClock(testAt), cfg, ws, fake, loopOpts...),
		Fake:    fake,
		Forge:   forge,
		Cfg:     cfg,
		WS:      ws,
		Root:    root,
		Tickets: fc.tickets,
	}
}

func (f *loopFixture) AuthoriseAll(t *testing.T) {
	t.Helper()
	for _, ticket := range f.Tickets {
		authoriseTicket(t, f.Store, ticket.URL, factoryHash("v0"), testAt)
	}
}

func (f *loopFixture) Tick(t *testing.T) {
	t.Helper()
	runOnce(t, f.Loop)
}

func (f *loopFixture) Latest(t *testing.T) map[string]derive.RunSummary {
	t.Helper()
	latest, err := f.Store.LatestRunsByTicket(t.Context())
	if err != nil {
		t.Fatalf("LatestRunsByTicket(): %v", err)
	}
	byURL := make(map[string]derive.RunSummary, len(latest))
	for url, summary := range latest {
		byURL[string(url)] = summary
	}
	return byURL
}

func factoryHash(name string) string {
	builtins, err := factory.Builtin()
	if err != nil {
		panic(err)
	}
	return builtins[name].Hash
}

type pushFixture struct {
	Repo, Origin, Worktree string
	Store                  *storepkg.Store
	Ticket                 storepkg.Ticket
	Obs                    *derive.Observation
	Forge                  *ghtest.Forge
	Loop                   *loop.Loop
	root                   string
	cfg                    config.Config
	ws                     config.Workspace
}

func newPushFixture(t *testing.T, opts ...loop.Option) *pushFixture {
	t.Helper()
	root, repo := repoWithOrigin(t)
	worktree := cutWorktree(t, repo, "cc-1")
	st := openStore(t)
	ticket := sandboxTicket("1")
	reconciletest.Tickets(t, st, ticket)
	cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
	forge := &ghtest.Forge{}
	forge.Seed(ghtest.Seed{Checkouts: map[string]string{worktree: "cc-1"}})
	f := &pushFixture{
		Repo: repo, Origin: filepath.Join(root, "remote.git"), Worktree: worktree,
		Store: st, Ticket: ticket, Forge: forge, root: root, cfg: cfg, ws: ws,
		Obs: &derive.Observation{Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): worktree},
			PRs: map[derive.BranchRef]derive.PR{}},
	}
	f.reset(testAt, runner.ProcessRunner{}, opts...)
	return f
}

func (f *pushFixture) reset(at time.Time, rn runner.Runner, opts ...loop.Option) {
	observe := func(context.Context) (derive.Observation, error) { return *f.Obs, nil }
	options := append([]loop.Option{loop.WithForge(f.Forge)}, opts...)
	f.Loop = newLoop(f.Store, observe, fixedClock(at), f.cfg, f.ws, rn, options...)
}

func (f *pushFixture) tick(t *testing.T) {
	t.Helper()
	runOnce(t, f.Loop)
}

func (f *pushFixture) head(t *testing.T, dir, ref string) string {
	t.Helper()
	return gittest.Run(t, dir, "rev-parse", ref)
}
