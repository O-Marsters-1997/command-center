package store

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
)

// Gauge holds the latest utilization and reset time for one window.
type Gauge struct {
	Utilization float64
	ResetsAt    time.Time
	At          time.Time
}

// LatestReadings omits windows with no reading.
func (s *Store) LatestReadings(ctx context.Context) (map[agentlog.Window]Gauge, error) {
	readings, err := s.LatestReadingsFull(ctx)
	if err != nil {
		return nil, fmt.Errorf("read latest readings: %w", err)
	}
	gauges := make(map[agentlog.Window]Gauge, len(readings))
	for window, r := range readings {
		gauges[window] = Gauge{Utilization: r.Utilization, ResetsAt: r.ResetsAt, At: r.At}
	}
	return gauges, nil
}
