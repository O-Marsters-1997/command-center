package reconcile

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/plan/option"
	"github.com/O-Marsters-1997/command-center/internal/store"
)

type Store interface {
	PlanInput(ctx context.Context) (plan.Input, error)
	QueueVerbIntent(ctx context.Context, v store.VerbRequest) (int64, error)
	PendingVerbIntents(ctx context.Context, verb plan.Verb) ([]store.VerbIntent, error)
	Tickets(ctx context.Context) ([]store.Ticket, error)
	LatestRunsByTicket(ctx context.Context) (map[plan.TicketURL]plan.RunSummary, error)
	LastError(ctx context.Context) (option.Option[store.TickError], error)
	LastObservation(ctx context.Context) (plan.Observation, bool, error)
	RecordSpawn(ctx context.Context, s store.Spawn) error
	RecordDisposition(ctx context.Context, d store.Disposition) error
	RecordPush(ctx context.Context, p store.Push) error
	RecordRefreshConflict(ctx context.Context, ticket, detail string, paths []store.ConflictPath) error
	RecordPrompt(ctx context.Context, runID int64, prompt string) error
	RecordQuestion(ctx context.Context, runID int64, question string) error
	InsertSessionRunSkeleton(ctx context.Context, r store.RunSkeleton) (int64, string, error)
	InsertCutFailedRun(ctx context.Context, r store.RunSkeleton, at time.Time) (int64, error)
	PendingRunsAwaitingDisposition(ctx context.Context) ([]store.PendingRun, error)
	RunBaseline(ctx context.Context, id plan.RunID) (string, error)
	PassRuns(ctx context.Context) (map[plan.TicketURL][]plan.StepRun, error)
}

var _ Store = (*store.Store)(nil)
