package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

type editTicketPayload struct {
	Branch    string   `json:"branch"`
	BlockedBy []string `json:"blocked_by"`
}

func (s *Store) QueueEditTicketIntent(ctx context.Context, e EditRequest) error {
	payload, err := json.Marshal(editTicketPayload{Branch: e.Branch, BlockedBy: nonNil(e.BlockedBy)})
	if err != nil {
		return fmt.Errorf("encode edit ticket intent payload for %s: %w", e.Ticket, err)
	}
	_, err = queueIntent(ctx, s.q, e.At, e.Ticket, "edit_ticket", payload, time.Time{}, derive.QueuedByOwner)
	return err
}

type EditTicketIntent struct {
	ID        int64
	TicketID  string
	Branch    string
	BlockedBy []string
}

// PendingEditTicketIntents orders unconsumed edits oldest first.
func (s *Store) PendingEditTicketIntents(ctx context.Context) ([]EditTicketIntent, error) {
	rows, err := s.q.PendingEditTicketIntents(ctx)
	if err != nil {
		return nil, fmt.Errorf("select edit ticket intents: %w", err)
	}

	intents := make([]EditTicketIntent, 0, len(rows))
	for _, row := range rows {
		var payload editTicketPayload
		if err := json.Unmarshal(row.Payload, &payload); err != nil {
			return nil, fmt.Errorf("decode edit ticket intent payload for %s: %w", row.TicketID, err)
		}
		intents = append(intents, EditTicketIntent{
			ID: row.ID, TicketID: row.TicketID, Branch: payload.Branch, BlockedBy: payload.BlockedBy,
		})
	}
	return intents, nil
}

// EditTicket refuses the entire edit if a blocker breaks the feature's closure.
func (s *Store) EditTicket(ctx context.Context, ticketURL, branch string, blockedBy []string) error {
	return s.inTx(ctx, func(q *sqlc.Queries) error {
		feature, err := q.GetTicketFeature(ctx, ticketURL)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("read feature for %s: %w", ticketURL, err)
		}
		if feature != "" {
			intended, err := featureTicketsWithOverride(ctx, q, feature, ticketBlockedBy{URL: ticketURL, BlockedBy: blockedBy})
			if err != nil {
				return err
			}
			obs, _, err := lastObservation(ctx, q)
			if err != nil {
				return err
			}
			if err := checkClosure(ctx, q, feature, intended, obs); err != nil {
				return err
			}
		}

		blob, err := encodeBlockedBy(ticketURL, blockedBy)
		if err != nil {
			return err
		}
		n, err := q.EditTicket(ctx, sqlc.EditTicketParams{Branch: branch, BlockedBy: blob, URL: ticketURL})
		return matchedRow(n, err, "edit ticket "+ticketURL)
	})
}
