package store

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

// RemovalRefusals returns each ticket's latest remove-worktree refusal.
func (s *Store) RemovalRefusals(ctx context.Context) (map[derive.TicketURL]derive.RemovalRefusal, error) {
	rows, err := s.q.ListLatestRemovalRefusals(ctx, string(EventRemoveWorktreeRefused))
	if err != nil {
		return nil, fmt.Errorf("select removal refusals: %w", err)
	}

	refusals := map[derive.TicketURL]derive.RemovalRefusal{}
	for _, row := range rows {
		if !row.TicketID.Valid {
			continue
		}
		refusals[derive.TicketURL(row.TicketID.String)] = derive.RemovalRefusal{
			Detail: decodeRefusalReason(row.Detail),
			At:     row.At,
		}
	}
	return refusals, nil
}
