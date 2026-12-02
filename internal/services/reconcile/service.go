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
	TrackPending(ctx context.Context, repo string) (bool, error)
	FeatureFirstLaunch(ctx context.Context, feature string) (time.Time, error)
	LastObservation(ctx context.Context) (plan.Observation, bool, error)
}

var _ Store = (*store.Store)(nil)
