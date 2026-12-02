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
	RunDetails(ctx context.Context, id plan.RunID) (store.RunDetails, error)
	SessionRunsForTicket(ctx context.Context, ticketID string) ([]store.SessionRun, error)
	IntentHistory(ctx context.Context, since time.Time) ([]plan.IntentRecord, error)
	Activities(ctx context.Context) ([]store.Activity, error)
	MergedWithdrawnTicket(ctx context.Context, url string) (store.Ticket, error)
	BoardTicketSpend(ctx context.Context, repo, feature string) (map[string]store.BoardTicketSpend, error)
}

var _ Store = (*store.Store)(nil)
