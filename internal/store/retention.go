package store

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/store/ccdb"
)

const (
	consumedIntentRetention = 30 * 24 * time.Hour
	tickErrorRetention      = 30 * 24 * time.Hour
	memorySampleRetention   = 7 * 24 * time.Hour
	pruneBatch              = 1000
)

// PruneHistory deletes at most one batch per table past the retention period.
func (s *Store) PruneHistory(ctx context.Context, now time.Time) error {
	now = now.UTC()
	if _, err := s.q.PruneConsumedIntents(ctx, ccdb.PruneConsumedIntentsParams{
		Before: notNullTime(now.Add(-consumedIntentRetention)), Batch: pruneBatch,
	}); err != nil {
		return fmt.Errorf("prune consumed intents: %w", err)
	}
	if _, err := s.q.PruneTickErrors(ctx, ccdb.PruneTickErrorsParams{
		Before: now.Add(-tickErrorRetention), Batch: pruneBatch,
	}); err != nil {
		return fmt.Errorf("prune tick errors: %w", err)
	}
	if _, err := s.q.PruneMemorySamples(ctx, ccdb.PruneMemorySamplesParams{
		Before: now.Add(-memorySampleRetention), Batch: pruneBatch,
	}); err != nil {
		return fmt.Errorf("prune memory samples: %w", err)
	}
	return nil
}
