package usage

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/agentlog"
	"github.com/O-Marsters-1997/command-center/internal/plan/spend"
)

const fitSpan = 7 * 24 * time.Hour

type Store interface {
	LatestReadings(ctx context.Context) (map[agentlog.Window]agentlog.Reading, error)
	RecordReadings(ctx context.Context, readings []agentlog.Reading) error
	RecordIntervals(ctx context.Context, intervals []spend.Interval) error
	IntervalsSince(ctx context.Context, since time.Time) ([]spend.Interval, error)
	CCCostUSD(ctx context.Context, now time.Time) (map[agentlog.Window]float64, error)
	Prune(ctx context.Context, now time.Time) error
}
