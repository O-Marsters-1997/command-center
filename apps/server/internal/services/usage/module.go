package usage

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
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

// RecordRun records a finished run's readings and the intervals they close,
// weighing transcripts under projectsDir at reading time (the claude CLI prunes them later).
func (m *Module) RecordRun(ctx context.Context, readings []agentlog.Reading, projectsDir string) error {
	if len(readings) == 0 {
		return nil
	}
	requests, err := agentlog.LoadRequests(projectsDir)
	if err != nil {
		return fmt.Errorf("load transcripts under %s: %w", projectsDir, err)
	}
	previous, err := m.deps.Store.LatestReadings(ctx)
	if err != nil {
		return fmt.Errorf("read previous readings: %w", err)
	}
	intervals := derive.Intervals(readings, previous, requests)
	if err := m.deps.Store.RecordReadings(ctx, readings); err != nil {
		return fmt.Errorf("record readings: %w", err)
	}
	if err := m.deps.Store.RecordIntervals(ctx, intervals); err != nil {
		return fmt.Errorf("record intervals: %w", err)
	}
	return nil
}

// RecordStatusline records the readings that differ from the latest per window.
func (m *Module) RecordStatusline(ctx context.Context, readings []agentlog.Reading) error {
	latest, err := m.deps.Store.LatestReadings(ctx)
	if err != nil {
		return fmt.Errorf("read latest readings: %w", err)
	}
	readings = slices.DeleteFunc(slices.Clone(readings), func(r agentlog.Reading) bool {
		prev, ok := latest[r.Window]
		return ok && prev.Utilization == r.Utilization && prev.ResetsAt.Equal(r.ResetsAt)
	})
	if len(readings) == 0 {
		return nil
	}
	if err := m.deps.Store.RecordReadings(ctx, readings); err != nil {
		return fmt.Errorf("record readings: %w", err)
	}
	return nil
}

// Prune deletes at most one batch per owned table past retention (readings 90d, intervals 14d).
func (m *Module) Prune(ctx context.Context, now time.Time) error {
	if err := m.deps.Store.Prune(ctx, now); err != nil {
		return fmt.Errorf("prune usage: %w", err)
	}
	return nil
}

func (m *Module) CostUSD(ctx context.Context, now time.Time) (map[agentlog.Window]float64, error) {
	cost, err := m.deps.Store.CCCostUSD(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("read cc cost: %w", err)
	}
	return cost, nil
}

// Spend is what a shell needs for gauges, the pause check and the weekly fit.
type Spend struct {
	Readings map[agentlog.Window]agentlog.Reading // latest per window; absent when none
	Fits     map[agentlog.Window]spend.Result     // trailing seven days; windows below spend.MinSamples omitted
	CCUSD    map[agentlog.Window]float64          // cc's own runs' cost in each window's trailing span
}

func (m *Module) Spend(ctx context.Context, now time.Time) (Spend, error) {
	readings, err := m.deps.Store.LatestReadings(ctx)
	if err != nil {
		return Spend{}, fmt.Errorf("read latest readings: %w", err)
	}
	intervals, err := m.deps.Store.IntervalsSince(ctx, now.Add(-fitSpan))
	if err != nil {
		return Spend{}, fmt.Errorf("read intervals: %w", err)
	}
	cost, err := m.deps.Store.CCCostUSD(ctx, now)
	if err != nil {
		return Spend{}, fmt.Errorf("read cc cost: %w", err)
	}
	return Spend{Readings: readings, Fits: derive.Fit(intervals, now), CCUSD: cost}, nil
}
