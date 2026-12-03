package loop

import (
	"context"
	"log/slog"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/memory"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/stream"
)

type forge interface {
	List(ctx context.Context, repoPath string, tracked []string) (gh.Snapshot, error)
	IssueTitles(ctx context.Context, repoPath string) (map[string]string, error)
	Create(ctx context.Context, repoPath, base, body string, draft bool, labels []string) error
	Ready(ctx context.Context, repoPath, branch string) error
	Edit(ctx context.Context, repoPath, branch, base string) error
	Comment(ctx context.Context, repoPath, branch, body string) error
	CloseIssue(ctx context.Context, repoPath, issueURL string) error
	FailedLog(ctx context.Context, repoPath, detailsURL string) (string, error)
	Attempt(ctx context.Context, repoPath, detailsURL string) (int, error)
	Rerun(ctx context.Context, repoPath, detailsURL string) error
}

type worktrees interface {
	New(ctx context.Context, repoPath, branch, baseRef string) error
	Remove(ctx context.Context, repoPath, branch string) error
}

type notifier interface {
	Notify(ctx context.Context, title, body string) error
}

type Usage interface {
	RecordRun(ctx context.Context, readings []agentlog.Reading, projectsDir string) error
	Prune(ctx context.Context, now time.Time) error
}

type MemorySink interface {
	RecordSample(ctx context.Context, s memory.Sample) error
	Prune(ctx context.Context, now time.Time) error
}

type Deps struct {
	Logger    *slog.Logger
	Store     *store.Store
	Usage     Usage
	Memory    MemorySink
	Repos     *repos.Module
	Reconcile *reconcile.Module
	Clock     Clock
	Runner    runner.Runner
	Observe   ObserveFunc
	Config    config.Config
	Workspace config.Workspace
}

type Option func(*Loop)

func WithForge(f forge) Option { return func(l *Loop) { l.forge = f } }

func WithWorktrees(w worktrees) Option { return func(l *Loop) { l.worktrees = w } }

func WithNotifier(n notifier) Option { return func(l *Loop) { l.notifier = n } }

func WithValidator(v ValidateFunc) Option { return func(l *Loop) { l.validate = v } }

func WithRemoteOf(r RemoteFunc) Option { return func(l *Loop) { l.remoteOf = r } }

func WithPublisher(p stream.Publisher) Option { return func(l *Loop) { l.publisher = p } }

func WithTracker(t tracker.Resolver) Option { return func(l *Loop) { l.trackerFor = t } }

func New(d Deps, opts ...Option) *Loop {
	l := &Loop{
		logger: d.Logger, store: d.Store, usage: d.Usage, memory: d.Memory, reconcile: d.Reconcile, observe: d.Observe,
		clock: d.Clock, runner: d.Runner,
		cfg: d.Config, ws: d.Workspace,
		worktrees: git.Library{},
		validate:  ValidateRepo,
		nudgeCh:   make(chan struct{}, 1),
		workflows: config.Workflows(),
		publisher: stream.Discard{},
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

type Nudger struct{ ch chan<- struct{} }

func (n Nudger) Nudge() {
	select {
	case n.ch <- struct{}{}:
	default:
	}
}

func (l *Loop) Nudger() Nudger { return Nudger{ch: l.nudgeCh} }

type tick struct {
	obs       plan.Observation
	prev      plan.Observation
	spawned   []plan.TicketURL
	cancelled map[int]bool
	timing    *tickTiming

	spawnedCommands int
}

func (t *tick) started() plan.Load {
	return plan.Load{Agents: len(t.spawned) - t.spawnedCommands, Commands: t.spawnedCommands}
}
