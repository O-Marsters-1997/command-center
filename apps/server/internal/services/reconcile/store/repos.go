package store

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

// QueueTrackIntent reports false if a Track is already pending for the repo.
func (s *Store) QueueTrackIntent(ctx context.Context, repo, seedPath string, at time.Time) (bool, error) {
	pending, err := s.TrackPending(ctx, repo)
	if err != nil {
		return false, fmt.Errorf("check pending track for %s: %w", repo, err)
	}
	if pending {
		return false, nil
	}
	req := VerbRequest{Ticket: repo, Verb: derive.VerbTrack, Payload: seedPath, At: at}
	if _, err := s.QueueVerbIntent(ctx, req); err != nil {
		return false, fmt.Errorf("queue track for %s: %w", repo, err)
	}
	return true, nil
}

// TrackPending matches repo names case-insensitively.
func (s *Store) TrackPending(ctx context.Context, repo string) (bool, error) {
	intents, err := s.PendingVerbIntents(ctx, derive.VerbTrack)
	if err != nil {
		return false, fmt.Errorf("select pending track intents: %w", err)
	}
	return slices.ContainsFunc(intents, func(i VerbIntent) bool { return strings.EqualFold(i.TicketID, repo) }), nil
}
