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
	SaveObservation(ctx context.Context, obs plan.Observation) error
	SaveLastVerdicts(ctx context.Context, verdicts map[string]string) error
	IncrementCheckingTicks(ctx context.Context, urls []plan.TicketURL) error
	ResetCheckingTicks(ctx context.Context, url plan.TicketURL) error
	DisarmTicket(ctx context.Context, ticketID string) error
	AppendEvent(ctx context.Context, e store.Event) error
	RecordTickError(ctx context.Context, e store.TickError) error
	PruneHistory(ctx context.Context, now time.Time) error
}

var _ Store = (*store.Store)(nil)
