package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

func (s *Store) Taken(ctx context.Context) (map[derive.TicketURL]time.Time, error) {
	rows, err := s.q.ListTaken(ctx)
	if err != nil {
		return nil, fmt.Errorf("select taken tickets: %w", err)
	}
	taken := make(map[derive.TicketURL]time.Time, len(rows))
	for _, r := range rows {
		taken[derive.TicketURL(r.URL)] = r.TakenAt.Time
	}
	return taken, nil
}

func (s *Store) SetTaken(ctx context.Context, ticket derive.TicketURL, at time.Time) error {
	arg := sqlc.SetTakenParams{URL: string(ticket), TakenAt: sql.NullTime{Time: at.UTC(), Valid: true}}
	if err := s.q.SetTaken(ctx, arg); err != nil {
		return fmt.Errorf("set taken for %s: %w", ticket, err)
	}
	return nil
}

func (s *Store) ClearTaken(ctx context.Context, ticket derive.TicketURL) error {
	if err := s.q.SetTaken(ctx, sqlc.SetTakenParams{URL: string(ticket)}); err != nil {
		return fmt.Errorf("clear taken for %s: %w", ticket, err)
	}
	return nil
}
