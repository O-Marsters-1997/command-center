package reconcile

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
)

type Store interface {
	PlanInput(ctx context.Context) (plan.Input, error)
	QueueVerbIntent(ctx context.Context, v store.VerbRequest) (int64, error)
	PendingVerbIntents(ctx context.Context, verb plan.Verb) ([]store.VerbIntent, error)
	ConsumeVerbIntent(ctx context.Context, id int64, c store.Consumption) error
	ApplyLaunchIntents(ctx context.Context, now time.Time) error
	WithdrawTicket(ctx context.Context, url string, now time.Time, merged bool) ([]plan.RunID, error)
	PendingEditTicketIntents(ctx context.Context) ([]store.EditTicketIntent, error)
	EditTicket(ctx context.Context, ticketURL, branch string, blockedBy []string) error
	ImportRepoTickets(ctx context.Context, feature, repo string, tickets []store.ImportedTicket, now time.Time) error
	RecordImportRefusal(ctx context.Context, feature, ticketURL, message string, now time.Time) error
	Tickets(ctx context.Context) ([]store.Ticket, error)
	LatestRunsByTicket(ctx context.Context) (map[plan.TicketURL]plan.RunSummary, error)
	LastError(ctx context.Context) (option.Option[store.TickError], error)
	TrackPending(ctx context.Context, repo string) (bool, error)
	FeatureFirstLaunch(ctx context.Context, feature string) (time.Time, error)
	LastObservation(ctx context.Context) (plan.Observation, bool, error)
	LastImportError(ctx context.Context) (store.ImportError, bool, error)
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
	SaveObservation(ctx context.Context, obs plan.Observation) error
	SaveLastVerdicts(ctx context.Context, verdicts map[string]string) error
	IncrementCheckingTicks(ctx context.Context, urls []plan.TicketURL) error
	ResetCheckingTicks(ctx context.Context, url plan.TicketURL) error
	DisarmTicket(ctx context.Context, ticketID string) error
	AppendEvent(ctx context.Context, e store.Event) error
	RecordTickError(ctx context.Context, e store.TickError) error
	PruneHistory(ctx context.Context, now time.Time) error
	RunDetails(ctx context.Context, id plan.RunID) (store.RunDetails, error)
	SessionRunsForTicket(ctx context.Context, ticketID string) ([]store.SessionRun, error)
	IntentHistory(ctx context.Context, since time.Time) ([]plan.IntentRecord, error)
	Activities(ctx context.Context) ([]store.Activity, error)
	MergedWithdrawnTicket(ctx context.Context, url string) (store.Ticket, error)
	BoardTicketSpend(ctx context.Context, repo, feature string) (map[string]store.BoardTicketSpend, error)
	QueueLaunchIntent(ctx context.Context, l store.LaunchRequest) error
	QueueEditTicketIntent(ctx context.Context, e store.EditRequest) error
	QueueTrackIntent(ctx context.Context, repo, seedPath string, at time.Time) (bool, error)
	Events(ctx context.Context) ([]store.Event, error)
	TicketEventsAfter(ctx context.Context, ticketURL string, afterID int64, limit int) ([]store.Event, error)
	WithdrawHeldIntent(ctx context.Context, id int64, now time.Time) error
	IntentConsumed(ctx context.Context, id int64) (bool, error)
	LatestRunLog(ctx context.Context, ticketURL string) (path string, ended bool, err error)
	Raise(ctx context.Context, ticket plan.TicketURL, tip plan.SHA, at time.Time) (int64, error)
	RequestChanges(ctx context.Context, ticket plan.TicketURL, payload store.FollowUpPayload, at time.Time) error
}

var _ Store = (*store.Store)(nil)
