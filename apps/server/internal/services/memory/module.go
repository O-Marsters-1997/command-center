package memory

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	mem "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/store"
)

type Deps struct {
	Store  Store
	Logger *slog.Logger
}

type Module struct{ deps Deps }

func Build(deps Deps) *Module { return &Module{deps: deps} }

func New(pool *pgxpool.Pool, logger *slog.Logger) *Module {
	return Build(Deps{Store: store.New(pool), Logger: logger})
}

// RecordSample writes one sample and its processes in one transaction. Caller: loop only (ADR 9).
func (m *Module) RecordSample(ctx context.Context, s mem.Sample) error {
	if err := m.deps.Store.RecordSample(ctx, s); err != nil {
		return fmt.Errorf("record memory sample: %w", err)
	}
	return nil
}

// Prune deletes at most one batch of samples past retention. Caller: loop only.
func (m *Module) Prune(ctx context.Context, now time.Time) error {
	if err := m.deps.Store.Prune(ctx, now.UTC().Add(-sampleRetention)); err != nil {
		return fmt.Errorf("prune memory: %w", err)
	}
	return nil
}

// Peaks returns the highest-used sample per w.Step() bucket in w.
func (m *Module) Peaks(ctx context.Context, w mem.Window) ([]mem.BucketPeak, error) {
	peaks, err := m.deps.Store.Peaks(ctx, w, w.Step())
	if err != nil {
		return nil, fmt.Errorf("read memory peaks: %w", err)
	}
	return peaks, nil
}

func (m *Module) Processes(ctx context.Context, id mem.SampleID) ([]mem.ProcFact, error) {
	procs, err := m.deps.Store.Processes(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("read memory processes: %w", err)
	}
	return procs, nil
}

// RunPeaks returns each run's peak summed RSS and the machine total at that sample; runs with no samples are absent.
func (m *Module) RunPeaks(ctx context.Context, runs []int64) (map[int64]mem.RunPeak, error) {
	peaks, err := m.deps.Store.RunPeaks(ctx, runs)
	if err != nil {
		return nil, fmt.Errorf("read memory run peaks: %w", err)
	}
	return peaks, nil
}
