package store

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/store/ccdb"
)

func (s *Store) RequestChanges(
	ctx context.Context, ticket plan.TicketURL, payload FollowUpPayload, at time.Time,
) error {
	encoded, err := payload.Encode()
	if err != nil {
		return fmt.Errorf("request changes on %s: %w", ticket, err)
	}
	err = s.inTx(ctx, func(q *ccdb.Queries) error {
		if err := q.DeleteReviewComments(ctx, string(ticket)); err != nil {
			return fmt.Errorf("delete review comments: %w", err)
		}
		_, err := queueVerbIntent(ctx, q, VerbRequest{
			Ticket: string(ticket), Verb: plan.VerbFollowUp, Payload: encoded, At: at,
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("request changes on %s: %w", ticket, err)
	}
	return nil
}

func (s *Store) Raise(ctx context.Context, ticket plan.TicketURL, tip plan.SHA, at time.Time) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(q *ccdb.Queries) error {
		if err := q.DeleteReviewComments(ctx, string(ticket)); err != nil {
			return fmt.Errorf("delete review comments: %w", err)
		}
		var err error
		id, err = queueVerbIntent(ctx, q, VerbRequest{
			Ticket: string(ticket), Verb: plan.VerbRaise, Payload: string(tip), At: at,
		})
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("raise %s: %w", ticket, err)
	}
	return id, nil
}
