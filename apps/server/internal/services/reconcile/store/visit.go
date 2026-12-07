package store

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

const metaLastVisit = "last_visit"

func (s *Store) LastVisit(ctx context.Context) (option.Option[time.Time], error) {
	var at time.Time
	found, err := s.getMeta(ctx, metaLastVisit, &at)
	if err != nil || !found {
		return option.None[time.Time](), err
	}
	return option.Some(at), nil
}

func (s *Store) MarkVisit(ctx context.Context, at time.Time) error {
	return s.putMeta(ctx, metaLastVisit, at.UTC())
}
