package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/store/sqlc"
)

const (
	fiveHourDuration  = 5 * time.Hour
	sevenDayDuration  = 7 * 24 * time.Hour
	readingRetention  = 90 * 24 * time.Hour
	intervalRetention = 14 * 24 * time.Hour
	pruneBatch        = 1000
)

type Store struct{ q *sqlc.Queries }

func New(pool *pgxpool.Pool) *Store {
	return &Store{q: sqlc.New(pool)}
}

func stamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// LatestReadings omits windows with no reading and retains each reading's timestamp.
func (s *Store) LatestReadings(ctx context.Context) (map[agentlog.Window]agentlog.Reading, error) {
	rows, err := s.q.LatestReadingsFull(ctx)
	if err != nil {
		return nil, fmt.Errorf("select latest readings: %w", err)
	}
	readings := make(map[agentlog.Window]agentlog.Reading, len(rows))
	for _, row := range rows {
		window := agentlog.Window(row.Window)
		readings[window] = agentlog.Reading{
			Window: window, At: row.At.Time, Utilization: row.Utilization, ResetsAt: row.ResetsAt.Time,
		}
	}
	return readings, nil
}

type readingRow struct {
	At          time.Time `json:"at"`
	Window      string    `json:"window"`
	Utilization float64   `json:"utilization"`
	ResetsAt    time.Time `json:"resets_at"`
}

// RecordReadings deduplicates readings from overlapping runs by time and window.
func (s *Store) RecordReadings(ctx context.Context, readings []agentlog.Reading) error {
	rows := make([]readingRow, len(readings))
	for i, r := range readings {
		rows[i] = readingRow{At: r.At.UTC(), Window: string(r.Window), Utilization: r.Utilization, ResetsAt: r.ResetsAt.UTC()}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("encode readings: %w", err)
	}
	if err := s.q.RecordReadings(ctx, encoded); err != nil {
		return fmt.Errorf("record %d readings: %w", len(readings), err)
	}
	return nil
}

type intervalRow struct {
	Window           string    `json:"window"`
	StartAt          time.Time `json:"start_at"`
	EndAt            time.Time `json:"end_at"`
	UtilizationStart float64   `json:"utilization_start"`
	UtilizationEnd   float64   `json:"utilization_end"`
	WeightUSD        float64   `json:"weight_usd"`
}

func (s *Store) RecordIntervals(ctx context.Context, intervals []derive.Interval) error {
	rows := make([]intervalRow, len(intervals))
	for i, iv := range intervals {
		rows[i] = intervalRow{
			Window: string(iv.Window), StartAt: iv.Start.UTC(), EndAt: iv.End.UTC(),
			UtilizationStart: iv.UtilizationStart, UtilizationEnd: iv.UtilizationEnd, WeightUSD: iv.WeightUSD,
		}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("encode intervals: %w", err)
	}
	if err := s.q.RecordIntervals(ctx, encoded); err != nil {
		return fmt.Errorf("record %d intervals: %w", len(intervals), err)
	}
	return nil
}

func (s *Store) IntervalsSince(ctx context.Context, since time.Time) ([]derive.Interval, error) {
	rows, err := s.q.ListIntervalsSince(ctx, stamp(since))
	if err != nil {
		return nil, fmt.Errorf("select intervals: %w", err)
	}
	intervals := make([]derive.Interval, len(rows))
	for i, row := range rows {
		intervals[i] = derive.Interval{
			Window: agentlog.Window(row.Window), Start: row.StartAt.Time, End: row.EndAt.Time,
			UtilizationStart: row.UtilizationStart, UtilizationEnd: row.UtilizationEnd, WeightUSD: row.WeightUsd,
		}
	}
	return intervals, nil
}

// CCCostUSD includes only cc's own runs within each window's trailing span.
func (s *Store) CCCostUSD(ctx context.Context, now time.Time) (map[agentlog.Window]float64, error) {
	row, err := s.q.CCCostSince(ctx, sqlc.CCCostSinceParams{
		FiveHourSince: stamp(now.Add(-fiveHourDuration)),
		SevenDaySince: stamp(now.Add(-sevenDayDuration)),
	})
	if err != nil {
		return nil, fmt.Errorf("select cc cost: %w", err)
	}
	return map[agentlog.Window]float64{
		agentlog.FiveHour: row.FiveHourUsd,
		agentlog.SevenDay: row.SevenDayUsd,
	}, nil
}

// Prune deletes at most one batch per table past retention and keeps each window's newest reading.
func (s *Store) Prune(ctx context.Context, now time.Time) error {
	now = now.UTC()
	if _, err := s.q.PruneReadings(ctx, sqlc.PruneReadingsParams{
		Before: stamp(now.Add(-readingRetention)), Batch: pruneBatch,
	}); err != nil {
		return fmt.Errorf("prune readings: %w", err)
	}
	if _, err := s.q.PruneIntervals(ctx, sqlc.PruneIntervalsParams{
		Before: stamp(now.Add(-intervalRetention)), Batch: pruneBatch,
	}); err != nil {
		return fmt.Errorf("prune intervals: %w", err)
	}
	return nil
}
