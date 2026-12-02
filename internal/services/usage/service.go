package usage

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/services/usage/derive"
)

const fitSpan = 7 * 24 * time.Hour

type Store interface {
	LatestReadings(ctx context.Context) (map[agentlog.Window]agentlog.Reading, error)
	RecordReadings(ctx context.Context, readings []agentlog.Reading) error
	RecordIntervals(ctx context.Context, intervals []derive.Interval) error
	IntervalsSince(ctx context.Context, since time.Time) ([]derive.Interval, error)
	CCCostUSD(ctx context.Context, now time.Time) (map[agentlog.Window]float64, error)
	Prune(ctx context.Context, now time.Time) error
}
