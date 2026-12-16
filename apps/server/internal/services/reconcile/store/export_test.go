package store

import (
	"context"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

func (s *Store) RunIDsForTicket(ctx context.Context, ticketID string) ([]int64, error) {
	return s.q.RunIDsForTicket(ctx, notNull(ticketID))
}

func (s *Store) SeedWorkflowRevision(ctx context.Context, name string, revision int) error {
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO workflows (name, revision) VALUES ($1, $2) ON CONFLICT (name) DO NOTHING`, name, revision); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO workflow_revisions (workflow, revision, hash, source, created_at) VALUES ($1, $2, 'h', 's', now())`,
		name, revision)
	return err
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
