package store

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/plan/memory"
	"github.com/O-Marsters-1997/command-center/internal/store/ccdb"
)

func (s *Store) MemoryPeaks(ctx context.Context, w memory.Window, step time.Duration) ([]memory.BucketPeak, error) {
	rows, err := s.q.MemoryPeaks(ctx, ccdb.MemoryPeaksParams{FromAt: w.From, ToAt: w.To, StepSecs: step.Seconds()})
	if err != nil {
		return nil, fmt.Errorf("select memory peaks: %w", err)
	}
	peaks := make([]memory.BucketPeak, len(rows))
	for i, r := range rows {
		peaks[i] = memory.BucketPeak{
			Start: r.SampledAt, Sample: memory.SampleID(r.ID), Total: r.TotalBytes, Used: r.UsedBytes,
		}
	}
	return peaks, nil
}

func (s *Store) MemoryProcesses(ctx context.Context, id memory.SampleID) ([]memory.ProcFact, error) {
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

func (s *Store) MemoryRunPeaks(ctx context.Context, runs []int64) (map[int64]memory.RunPeak, error) {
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
