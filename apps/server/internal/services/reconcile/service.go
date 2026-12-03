package reconcile

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type Store interface {
	PlanInput(ctx context.Context) (derive.Input, error)
	QueueVerbIntent(ctx context.Context, v store.VerbRequest) (int64, error)
	PendingVerbIntents(ctx context.Context, verb derive.Verb) ([]store.VerbIntent, error)
	ConsumeVerbIntent(ctx context.Context, id int64, c store.Consumption) error
	ApplyLaunchIntents(ctx context.Context, now time.Time) error
	WithdrawTicket(ctx context.Context, url string, now time.Time, merged bool) ([]derive.RunID, error)
	PendingEditTicketIntents(ctx context.Context) ([]store.EditTicketIntent, error)
	EditTicket(ctx context.Context, ticketURL, branch string, blockedBy []string) error
	ImportRepoTickets(ctx context.Context, feature, repo string, tickets []store.ImportedTicket, now time.Time) error
	RecordImportRefusal(ctx context.Context, feature, ticketURL, message string, now time.Time) error
	Tickets(ctx context.Context) ([]store.Ticket, error)
	LatestRunsByTicket(ctx context.Context) (map[derive.TicketURL]derive.RunSummary, error)
	LastError(ctx context.Context) (option.Option[store.TickError], error)
	TrackPending(ctx context.Context, repo string) (bool, error)
	FeatureFirstLaunch(ctx context.Context, feature string) (time.Time, error)
	LastObservation(ctx context.Context) (derive.Observation, bool, error)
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
	RunBaseline(ctx context.Context, id derive.RunID) (string, error)
	PassRuns(ctx context.Context) (map[derive.TicketURL][]workflow.StepRun, error)
	SaveObservation(ctx context.Context, obs derive.Observation) error
	SaveLastVerdicts(ctx context.Context, verdicts map[string]string) error
	IncrementCheckingTicks(ctx context.Context, urls []derive.TicketURL) error
	ResetCheckingTicks(ctx context.Context, url derive.TicketURL) error
	DisarmTicket(ctx context.Context, ticketID string) error
	AppendEvent(ctx context.Context, e store.Event) error
	RecordTickError(ctx context.Context, e store.TickError) error
	PruneHistory(ctx context.Context, now time.Time) error
	RunDetails(ctx context.Context, id derive.RunID) (store.RunDetails, error)
	SessionRunsForTicket(ctx context.Context, ticketID string) ([]store.SessionRun, error)
	IntentHistory(ctx context.Context, since time.Time) ([]derive.IntentRecord, error)
	Activities(ctx context.Context) ([]store.Activity, error)
	MergedWithdrawnTicket(ctx context.Context, url string) (store.Ticket, error)
	BoardTicketSpend(ctx context.Context, repo, feature string) (map[string]store.BoardTicketSpend, error)
	QueueLaunchIntent(ctx context.Context, l store.LaunchRequest) error
	QueueEditTicketIntent(ctx context.Context, e store.EditRequest) error
	QueueTrackIntent(ctx context.Context, repo, seedPath string, at time.Time) (bool, error)
	Events(ctx context.Context) ([]store.Event, error)
	TicketEventsAfter(ctx context.Context, ticketURL string, afterID int64, limit int) ([]store.Event, error)
	LastPushedTips(ctx context.Context) (map[derive.TicketURL]derive.SHA, error)
	WithdrawHeldIntent(ctx context.Context, id int64, now time.Time) error
	IntentConsumed(ctx context.Context, id int64) (bool, error)
	LatestRunLog(ctx context.Context, ticketURL string) (path string, ended bool, err error)
	Raise(ctx context.Context, ticket derive.TicketURL, tip derive.SHA, at time.Time) (int64, error)
	RequestChanges(ctx context.Context, ticket derive.TicketURL, payload store.FollowUpPayload, at time.Time) error
}

var _ Store = (*store.Store)(nil)
