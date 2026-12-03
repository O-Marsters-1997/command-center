package store

import (
	"context"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

func (s *Store) RunIDsForTicket(ctx context.Context, ticketID string) ([]int64, error) {
	return s.q.RunIDsForTicket(ctx, notNull(ticketID))
}

func (s *Store) AppendEventThenCancel(ctx context.Context, cancel context.CancelFunc, fnErr error) error {
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		event := sqlc.AppendEventReturningIDParams{Kind: string(EventTickError)}
		if _, err := q.AppendEventReturningID(ctx, event); err != nil {
			return err
		}
		cancel()
		return fnErr
	})
}
