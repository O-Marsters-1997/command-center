package loop

import (
	"context"
	"log/slog"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
)

const DiskSampleInterval = 5 * time.Minute

type DiskSampler struct {
	Logger    *slog.Logger
	Disk      git.DiskUsage
	Readings  *published.DiskReadings
	Clock     Clock
	Paths     func() []string
	Publisher stream.Publisher
}

func (s *DiskSampler) Run(ctx context.Context) error {
	for {
		s.SampleOnce(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-s.Clock.After(DiskSampleInterval):
		}
	}
}

func (s *DiskSampler) SampleOnce(ctx context.Context) {
	measured := false
	for _, path := range s.Paths() {
		n, err := s.Disk.Bytes(ctx, path)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.Logger.Warn("measure worktree disk", "path", path, "err", err)
			continue
		}
		s.Readings.Set(path, published.DiskReading{Bytes: n, At: s.Clock.Now()})
		measured = true
	}
	if measured && s.Publisher != nil {
		s.Publisher.Publish(stream.Tick)
	}
}
