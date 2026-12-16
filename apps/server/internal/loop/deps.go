package loop

import (
	"context"
	"log/slog"
	"reflect"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type reconciler interface {
	Load(ctx context.Context) (derive.Input, error)
	CurrentWorkflow(ctx context.Context, name string) (reconcile.Workflow, error)
	ResolveWorkflow(ctx context.Context, subject factory.Subject) (reconcile.Workflow, error)
	Frame(ctx context.Context, now time.Time, obs, prev derive.Observation) (reconcile.Frame, error)

	Absorb(ctx context.Context, a reconcile.Absorption) error
	AppendEvent(ctx context.Context, e reconcile.Event) error
	Consume(ctx context.Context, id int64, c reconcile.Consumption) error
	SetLaunchPause(ctx context.Context, paused bool, at time.Time) error
	LatestPlan(ctx context.Context, feature string) (reconcile.Plan, error)
	DecidePlan(ctx context.Context, id int64, from, to reconcile.PlanState, at time.Time) error
	SetTaken(ctx context.Context, ticket derive.TicketURL, at time.Time) error
	ClearTaken(ctx context.Context, ticket derive.TicketURL) error
	RecordPush(ctx context.Context, p reconcile.Push) error
	RecordSpawn(ctx context.Context, sp reconcile.Spawn) error
	RecordDisposition(ctx context.Context, d reconcile.Disposition) error
	RecordRefreshConflict(ctx context.Context, c reconcile.RefreshConflict) error
	RecordPrompt(ctx context.Context, runID derive.RunID, prompt string) error
	RecordQuestion(ctx context.Context, runID derive.RunID, question string) error
	InsertSessionRunSkeleton(ctx context.Context, r reconcile.RunSkeleton) (derive.RunID, string, error)
	PlanJobs(ctx context.Context) ([]reconcile.PlanJob, error)
	StartPlan(ctx context.Context, feature, specRef, spec, workflowName string, now time.Time) (int64, int, error)
	InsertPlanRun(ctx context.Context, planID int64, step reconcile.StepName, ref reconcile.WorkflowRef) (int64, error)
	ProposePlan(ctx context.Context, id int64, file reconcile.PlanFile) error
	RefusePlan(ctx context.Context, id int64, reason string, at time.Time) error
	InsertCutFailedRun(ctx context.Context, r reconcile.RunSkeleton, at time.Time) (derive.RunID, error)
	ApplyLaunches(ctx context.Context, now time.Time) error
	Withdraw(ctx context.Context, ticket derive.TicketURL, now time.Time, settled reconcile.Settlement) error
	ClaimExpiredRunLogs(ctx context.Context, now time.Time) ([]derive.RunID, error)
	Queue(ctx context.Context, v reconcile.VerbRequest) (int64, error)
	ImportTickets(
		ctx context.Context, feature, repo string, tickets []reconcile.ImportedTicket, now time.Time,
	) error
	EditTicket(ctx context.Context, ticketURL, branch string, blockedBy []string) error
	RecordImportRefusal(ctx context.Context, feature, repo, ticketURL, message string, now time.Time) error
	RecordTickError(ctx context.Context, at time.Time, msg string) error
	PruneHistory(ctx context.Context, now time.Time) error
}

type ticketReporter interface {
	Ticket(ctx context.Context, ticketURL string, fit spend.Result) (insights.TicketReport, error)
}

type forge interface {
	List(ctx context.Context, repoPath string, tracked []string) (gh.Snapshot, error)
	IssueTitles(ctx context.Context, repoPath string) (map[string]string, error)
	CreatePR(ctx context.Context, repoPath string, pr gh.CreatePR) (gh.PR, error)
	Ready(ctx context.Context, repoPath, branch string) error
	Edit(ctx context.Context, repoPath, branch, base string) error
	Comment(ctx context.Context, repoPath, branch, body string) error
	EditPR(ctx context.Context, repoPath string, number int, body string, addLabels []string) error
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
	RecordRun(ctx context.Context, readings []spend.Reading, requests []spend.Request) error
	Prune(ctx context.Context, now time.Time) error
}

type MemorySink interface {
	RecordSample(ctx context.Context, s memory.Sample) error
	Prune(ctx context.Context, now time.Time) error
}

type Deps struct {
	Logger    *slog.Logger
	Reconcile reconciler
	Insights  ticketReporter
	Usage     Usage
	Memory    MemorySink
	Repos     *repos.Module
	Clock     Clock
	Runner    runner.Runner
	Harness   harness.Harness
	Logs      harness.Logs
	Observe   ObserveFunc
	Forge     forge
	Worktrees worktrees
	Notifier  notifier
	Validate  ValidateFunc
	RemoteOf  RemoteFunc
	Board     *published.Board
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
		reconcile: d.Reconcile, insights: d.Insights, observe: d.Observe, clock: d.Clock, runner: d.Runner,
		harness: d.Harness,
		logs:    d.Logs,
		forge:   d.Forge, worktrees: d.Worktrees, notifier: d.Notifier,
		validate: d.Validate, remoteOf: d.RemoteOf, board: d.Board,
		cfg: d.Config, ws: d.Workspace,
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
	input     derive.Input
	spawned   []derive.TicketURL
	cancelled map[int]bool
	timing    *tickTiming

	spawnedCommands int
}

func (t *tick) started() derive.Load {
	return derive.Load{Agents: len(t.spawned) - t.spawnedCommands, Commands: t.spawnedCommands}
}
