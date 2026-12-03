package memory

import (
	"context"
	"time"

	mem "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
)

const sampleRetention = 7 * 24 * time.Hour

type Store interface {
	RecordSample(ctx context.Context, s mem.Sample) error
	Prune(ctx context.Context, before time.Time) error
	Peaks(ctx context.Context, w mem.Window, step time.Duration) ([]mem.BucketPeak, error)
	Processes(ctx context.Context, id mem.SampleID) ([]mem.ProcFact, error)
	RunPeaks(ctx context.Context, runs []int64) (map[int64]mem.RunPeak, error)
}
