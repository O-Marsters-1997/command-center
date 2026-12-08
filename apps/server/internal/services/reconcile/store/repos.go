package store

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

// QueueTrack reports false if a Track is already pending for the repo.
func (s *Store) QueueTrack(ctx context.Context, repo, seedPath string, at time.Time) (bool, error) {
	return s.queueRepoIntent(ctx, VerbRequest{Ticket: repo, Verb: derive.VerbTrack, Payload: seedPath, At: at})
}

func (s *Store) QueueRepoRefresh(ctx context.Context, repo string, at time.Time) (bool, error) {
	return s.queueRepoIntent(ctx, VerbRequest{Ticket: repo, Verb: derive.VerbRefreshRepo, At: at})
}

// TrackPending matches repo names case-insensitively.
func (s *Store) TrackPending(ctx context.Context, repo string) (bool, error) {
	return s.repoIntentPending(ctx, derive.VerbTrack, repo)
}

func (s *Store) queueRepoIntent(ctx context.Context, req VerbRequest) (bool, error) {
	pending, err := s.repoIntentPending(ctx, req.Verb, req.Ticket)
	if err != nil {
		return false, fmt.Errorf("check pending %s for %s: %w", req.Verb, req.Ticket, err)
	}
	if pending {
		return false, nil
	}
	if _, err := s.Queue(ctx, req); err != nil {
		return false, fmt.Errorf("queue %s for %s: %w", req.Verb, req.Ticket, err)
	}
	return true, nil
}

func (s *Store) repoIntentPending(ctx context.Context, verb derive.Verb, repo string) (bool, error) {
	intents, err := s.PendingIntents(ctx, verb)
	if err != nil {
		return false, fmt.Errorf("select pending %s intents: %w", verb, err)
	}
	return slices.ContainsFunc(intents, func(i derive.Intent) bool {
		return strings.EqualFold(string(i.Ticket), repo)
	}), nil
}
