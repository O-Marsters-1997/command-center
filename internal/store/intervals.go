package store

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
)

// LatestReadingsFull omits windows with no reading and retains each reading's timestamp.
func (s *Store) LatestReadingsFull(ctx context.Context) (map[agentlog.Window]agentlog.Reading, error) {
	rows, err := s.q.LatestReadingsFull(ctx)
	if err != nil {
		return nil, fmt.Errorf("select latest readings: %w", err)
	}
	readings := make(map[agentlog.Window]agentlog.Reading, len(rows))
	for _, row := range rows {
		readings[agentlog.Window(row.Window)] = agentlog.Reading{
			Window: agentlog.Window(row.Window), At: row.At,
			Utilization: row.Utilization, ResetsAt: row.ResetsAt,
		}
	}
	return readings, nil
}
