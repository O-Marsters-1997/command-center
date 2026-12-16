package usage

import (
	"context"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

const fitSpan = 7 * 24 * time.Hour

type Store interface {
	LatestReadings(ctx context.Context) (map[spend.Window]spend.Reading, error)
	RecordReadings(ctx context.Context, readings []spend.Reading) error
	RecordIntervals(ctx context.Context, intervals []derive.Interval) error
	IntervalsSince(ctx context.Context, since time.Time) ([]derive.Interval, error)
	CCCostUSD(ctx context.Context, now time.Time) (map[spend.Window]float64, error)
	Prune(ctx context.Context, now time.Time) error
}
