package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

func (s *Store) LaunchPause(ctx context.Context) (option.Option[time.Time], error) {
	at, err := s.q.GetLaunchPause(ctx)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return option.None[time.Time](), nil
	case err != nil:
		return option.None[time.Time](), fmt.Errorf("select launch pause: %w", err)
	}
	return option.Some(at), nil
}

func (s *Store) SetLaunchPause(ctx context.Context, paused bool, at time.Time) error {
	if !paused {
		if err := s.q.DeleteLaunchPause(ctx); err != nil {
			return fmt.Errorf("delete launch pause: %w", err)
		}
		return nil
	}
	if err := s.q.PutLaunchPause(ctx, at.UTC()); err != nil {
		return fmt.Errorf("upsert launch pause: %w", err)
	}
	return nil
}
