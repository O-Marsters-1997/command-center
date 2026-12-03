package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	memory "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/store/sqlc"
)

const pruneBatch = 1000

type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

func stamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func (s *Store) Peaks(ctx context.Context, w memory.Window, step time.Duration) ([]memory.BucketPeak, error) {
	rows, err := s.q.MemoryPeaks(ctx, sqlc.MemoryPeaksParams{
		FromAt: stamp(w.From), ToAt: stamp(w.To), StepSecs: step.Seconds(),
	})
	if err != nil {
		return nil, fmt.Errorf("select memory peaks: %w", err)
	}
	peaks := make([]memory.BucketPeak, len(rows))
	for i, r := range rows {
		peaks[i] = memory.BucketPeak{
			Start: r.SampledAt.Time, Sample: memory.SampleID(r.ID), Total: r.TotalBytes, Used: r.UsedBytes,
		}
	}
	return peaks, nil
}

func (s *Store) Processes(ctx context.Context, id memory.SampleID) ([]memory.ProcFact, error) {
	rows, err := s.q.MemoryProcesses(ctx, int64(id))
	if err != nil {
		return nil, fmt.Errorf("select memory processes: %w", err)
	}
	procs := make([]memory.ProcFact, len(rows))
	for i, r := range rows {
		procs[i] = memory.ProcFact{RunID: r.RunID, Pid: int(r.Pid), Name: r.Name, Args: r.Args, RSS: r.RssBytes}
	}
	return procs, nil
}

type procRow struct {
	RunID    int64  `json:"run_id"`
	Pid      int    `json:"pid"`
	Name     string `json:"name"`
	Args     string `json:"args"`
	RSSBytes int64  `json:"rss_bytes"`
}

// RecordSample writes the sample and its processes in one transaction.
func (s *Store) RecordSample(ctx context.Context, sm memory.Sample) error {
	rows := make([]procRow, len(sm.Procs))
	for i, p := range sm.Procs {
		rows[i] = procRow{RunID: p.RunID, Pid: p.Pid, Name: p.Name, Args: p.Args, RSSBytes: p.RSS}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("encode memory processes: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	q := s.q.WithTx(tx)
	id, err := q.InsertMemorySample(ctx, sqlc.InsertMemorySampleParams{
		SampledAt: stamp(sm.At.UTC()), TotalBytes: sm.Total, UsedBytes: sm.Used,
	})
	if err == nil {
		err = q.InsertMemoryProcesses(ctx, sqlc.InsertMemoryProcessesParams{SampleID: id, Procs: encoded})
	}
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			err = errors.Join(err, rbErr)
		}
		return fmt.Errorf("insert memory sample: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// Prune deletes at most one batch of samples older than before; processes cascade.
func (s *Store) Prune(ctx context.Context, before time.Time) error {
	if _, err := s.q.PruneMemorySamples(ctx, sqlc.PruneMemorySamplesParams{
		Before: stamp(before.UTC()), Batch: pruneBatch,
	}); err != nil {
		return fmt.Errorf("prune memory samples: %w", err)
	}
	return nil
}

func (s *Store) RunPeaks(ctx context.Context, runs []int64) (map[int64]memory.RunPeak, error) {
	ids := make([]string, len(runs))
	for i, id := range runs {
		ids[i] = strconv.FormatInt(id, 10)
	}
	rows, err := s.q.MemoryRunPeaks(ctx, strings.Join(ids, ","))
	if err != nil {
		return nil, fmt.Errorf("read memory run peaks: %w", err)
	}
	peaks := make(map[int64]memory.RunPeak, len(rows))
	for _, r := range rows {
		peaks[r.RunID] = memory.RunPeak{RSS: r.RssBytes, Total: r.TotalBytes}
	}
	return peaks, nil
}
