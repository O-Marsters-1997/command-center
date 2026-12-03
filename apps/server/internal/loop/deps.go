package loop

import (
	"context"
	"log/slog"
	"reflect"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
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
	Reconcile *reconcile.Module
	Usage     Usage
	Memory    MemorySink
	Repos     *repos.Module
	Clock     Clock
	Runner    runner.Runner
	Observe   ObserveFunc
	Forge     forge
	Worktrees worktrees
	Notifier  notifier
	Validate  ValidateFunc
	RemoteOf  RemoteFunc
	Publisher stream.Publisher
	Workflows map[string]reconcile.Workflow
	Config    config.Config
	Workspace config.Workspace
}

func New(d Deps) *Loop {
	v := reflect.ValueOf(d)
	for i := range v.NumField() {
		f := v.Field(i)
		nilable := slices.Contains([]reflect.Kind{reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map}, f.Kind())
		if nilable && f.IsNil() {
			panic("loop.New: Deps." + v.Type().Field(i).Name + " is required")
		}
	}
	return &Loop{
		logger: d.Logger, usage: d.Usage, memory: d.Memory, repos: d.Repos,
		reconcile: d.Reconcile, observe: d.Observe, clock: d.Clock, runner: d.Runner,
		forge: d.Forge, worktrees: d.Worktrees, notifier: d.Notifier,
		validate: d.Validate, remoteOf: d.RemoteOf, publisher: d.Publisher,
		workflows: d.Workflows, cfg: d.Config, ws: d.Workspace,
		nudgeCh: make(chan struct{}, 1),
	}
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
	obs       derive.Observation
	prev      derive.Observation
	spawned   []derive.TicketURL
	cancelled map[int]bool
	timing    *tickTiming

	spawnedCommands int
}

func (t *tick) started() derive.Load {
	return derive.Load{Agents: len(t.spawned) - t.spawnedCommands, Commands: t.spawnedCommands}
}
