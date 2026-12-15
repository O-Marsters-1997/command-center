package memory_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory"
	mem "github.com/O-Marsters-1997/command-center/apps/server/internal/services/memory/derive"
	rderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

var now = time.Date(2026, 9, 28, 12, 0, 0, 0, time.UTC)

func openModule(t *testing.T) (*memory.Module, *store.Store) {
	t.Helper()
	st := cctest.Store(t)
	return memory.New(cctest.Pool(st), nil), st
}

func insertRun(t *testing.T, st *store.Store) int64 {
	t.Helper()
	ticket := store.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1-first"}
	if err := st.UpsertTickets(t.Context(), []store.Ticket{ticket}); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	id, _, err := st.InsertSessionRunSkeleton(t.Context(), store.RunSkeleton{
		Ticket: ticket.URL, Kind: rderive.RunKindAgent, BaselineSHA: "deadbeef", PromptHash: "hash-1",
		Workflow: reconciletest.DefaultRef,
	})
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	return int64(id)
}

func TestModule_RecordSampleReadsBackThroughPeaksAndProcesses(t *testing.T) {
	t.Parallel()
	m, st := openModule(t)
	run := insertRun(t, st)
	procs := []mem.ProcFact{{RunID: run, Pid: 1, Name: "a", Args: "x", RSS: 10}, {RunID: run, Pid: 2, Name: "b", RSS: 20}}
	if err := m.RecordSample(t.Context(), mem.Sample{At: now, Total: 100, Used: 50, Procs: procs}); err != nil {
		t.Fatalf("RecordSample: %v", err)
	}

	peaks, err := m.Peaks(t.Context(), mem.Window{From: now.Add(-time.Minute), To: now.Add(time.Minute)})
	if err != nil {
		t.Fatalf("Peaks: %v", err)
	}
	if len(peaks) != 1 || peaks[0].Total != 100 || peaks[0].Used != 50 || !peaks[0].Start.Equal(now) {
		t.Fatalf("Peaks = %+v, want one sample at %v with total 100 used 50", peaks, now)
	}
	got, err := m.Processes(t.Context(), peaks[0].Sample)
	if err != nil {
		t.Fatalf("Processes: %v", err)
	}
	if diff := cmp.Diff(procs, got); diff != "" {
		t.Errorf("Processes mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_RunPeaksKeepsHeaviestSample(t *testing.T) {
	t.Parallel()
	m, st := openModule(t)
	a := insertRun(t, st)
	samples := []mem.Sample{
		{At: now, Total: 100, Procs: []mem.ProcFact{{RunID: a, Pid: 1, RSS: 10}, {RunID: a, Pid: 2, RSS: 20}}},
		{At: now.Add(time.Minute), Total: 200, Procs: []mem.ProcFact{{RunID: a, Pid: 1, RSS: 25}}},
	}
	for _, s := range samples {
		if err := m.RecordSample(t.Context(), s); err != nil {
			t.Fatalf("RecordSample: %v", err)
		}
	}

	got, err := m.RunPeaks(t.Context(), []int64{a, a + 1})
	if err != nil {
		t.Fatalf("RunPeaks: %v", err)
	}
	want := map[int64]mem.RunPeak{a: {RSS: 30, Total: 100}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("RunPeaks mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_PruneDeletesOnlyPastRetention(t *testing.T) {
	t.Parallel()
	m, st := openModule(t)
	run := insertRun(t, st)
	old := now.Add(-8 * 24 * time.Hour)
	for _, at := range []time.Time{old, now} {
		sample := mem.Sample{At: at, Total: 100, Used: 1, Procs: []mem.ProcFact{{RunID: run, Pid: 1, RSS: 1}}}
		if err := m.RecordSample(t.Context(), sample); err != nil {
			t.Fatalf("RecordSample: %v", err)
		}
	}
	around := func(at time.Time) mem.Window { return mem.Window{From: at.Add(-time.Minute), To: at.Add(time.Minute)} }
	oldPeaks, err := m.Peaks(t.Context(), around(old))
	if err != nil || len(oldPeaks) != 1 {
		t.Fatalf("Peaks before prune = %v, %v; want one old sample", oldPeaks, err)
	}

	if err := m.Prune(t.Context(), now); err != nil {
		t.Fatalf("Prune: %v", err)
	}

	if peaks, _ := m.Peaks(t.Context(), around(old)); len(peaks) != 0 {
		t.Errorf("old sample survived prune: %v", peaks)
	}
	if procs, _ := m.Processes(t.Context(), oldPeaks[0].Sample); len(procs) != 0 {
		t.Errorf("old sample's processes survived prune: %v", procs)
	}
	if peaks, _ := m.Peaks(t.Context(), around(now)); len(peaks) != 1 {
		t.Errorf("recent sample pruned: %v", peaks)
	}
}
