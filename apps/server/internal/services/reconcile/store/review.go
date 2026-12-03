package store

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

func (s *Store) RequestChanges(
	ctx context.Context, ticket derive.TicketURL, payload FollowUpPayload, at time.Time,
) error {
	encoded, err := payload.Encode()
	if err != nil {
		return fmt.Errorf("request changes on %s: %w", ticket, err)
	}
	err = s.inTx(ctx, func(q *sqlc.Queries) error {
		_, err := queueVerbIntent(ctx, q, VerbRequest{
			Ticket: string(ticket), Verb: derive.VerbFollowUp, Payload: encoded, At: at,
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("request changes on %s: %w", ticket, err)
	}
	return nil
}

func (s *Store) Raise(ctx context.Context, ticket derive.TicketURL, tip derive.SHA, at time.Time) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		var err error
		id, err = queueVerbIntent(ctx, q, VerbRequest{
			Ticket: string(ticket), Verb: derive.VerbRaise, Payload: string(tip), At: at,
		})
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("raise %s: %w", ticket, err)
	}
	return id, nil
}
