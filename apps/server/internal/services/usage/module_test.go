package usage_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

var start = time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC)

func openModule(t *testing.T) (*usage.Module, *pgxpool.Pool) {
	t.Helper()
	pool := cctest.Pool(cctest.Store(t))
	return usage.New(pool, nil), pool
}

func fiveHourReading(i int) agentlog.Reading {
	at := start.Add(time.Duration(i) * time.Hour)
	return agentlog.Reading{
		Window: agentlog.FiveHour, Utilization: float64(i) * 0.02, ResetsAt: at.Add(5 * time.Hour), At: at,
	}
}

func writeTranscript(t *testing.T, n int) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "proj")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("Mkdir(%s): %v", dir, err)
	}
	var lines string
	for i := range n {
		at := start.Add(time.Duration(i)*time.Hour + 30*time.Minute)
		lines += fmt.Sprintf(
			`{"type":"assistant","timestamp":%q,"request_id":"r%d",`+
				`"message":{"model":"claude-sonnet-5","usage":{"input_tokens":1000000}}}`+"\n",
			at.Format(time.RFC3339), i,
		)
	}
	if err := os.WriteFile(filepath.Join(dir, "session.jsonl"), []byte(lines), 0o644); err != nil {
		t.Fatalf("WriteFile(session.jsonl): %v", err)
	}
	return filepath.Dir(dir)
}

func recordRuns(t *testing.T, m *usage.Module, n int, projectsDir string) {
	t.Helper()
	for i := range n {
		if err := m.RecordRun(t.Context(), []agentlog.Reading{fiveHourReading(i)}, projectsDir); err != nil {
			t.Fatalf("RecordRun(reading %d): %v", i, err)
		}
	}
}

func countRows(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestModule_RecordRun(t *testing.T) {
	t.Parallel()

	t.Run("readings produce intervals the fit weighs", func(t *testing.T) {
		t.Parallel()
		m, _ := openModule(t)
		recordRuns(t, m, 6, writeTranscript(t, 5))

		got, err := m.Spend(t.Context(), start.Add(6*time.Hour))
		if err != nil {
			t.Fatalf("Spend: %v", err)
		}
		fit, ok := got.Fits[agentlog.FiveHour]
		if !ok {
			t.Fatalf("Spend().Fits = %+v, want a five_hour result", got.Fits)
		}
		const wantFactor = 0.02 / 6.40
		if fit.Samples != 5 || fit.Factor < wantFactor*0.99 || fit.Factor > wantFactor*1.01 {
			t.Errorf("Spend().Fits[five_hour] = %d samples, factor %v, want 5 samples within 1%% of %v",
				fit.Samples, fit.Factor, wantFactor)
		}
	})

	t.Run("no readings records nothing", func(t *testing.T) {
		t.Parallel()
		m, pool := openModule(t)
		if err := m.RecordRun(t.Context(), nil, t.TempDir()); err != nil {
			t.Fatalf("RecordRun: %v", err)
		}
		if n := countRows(t, pool, "utilization_readings"); n != 0 {
			t.Errorf("readings after RecordRun(nil) = %d, want 0", n)
		}
	})
}

func TestModule_RecordStatusline(t *testing.T) {
	m, pool := openModule(t)
	first := fiveHourReading(1)
	repeat := first
	repeat.At = first.At.Add(time.Minute)
	changed := first
	changed.At = first.At.Add(2 * time.Minute)
	changed.Utilization += 0.01

	for _, step := range []struct {
		name    string
		reading agentlog.Reading
		wantRow int
		wantAt  time.Time
	}{
		{"first reading is recorded", first, 1, first.At},
		{"a repeat is skipped", repeat, 1, first.At},
		{"a changed utilization is recorded", changed, 2, changed.At},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := m.RecordStatusline(t.Context(), []agentlog.Reading{step.reading}); err != nil {
				t.Fatalf("RecordStatusline: %v", err)
			}
			if n := countRows(t, pool, "utilization_readings"); n != step.wantRow {
				t.Errorf("readings = %d, want %d", n, step.wantRow)
			}
			got, err := m.Spend(t.Context(), start)
			if err != nil {
				t.Fatalf("Spend: %v", err)
			}
			if at := got.Readings[agentlog.FiveHour].At; !at.Equal(step.wantAt) {
				t.Errorf("latest reading at %s, want %s", at, step.wantAt)
			}
		})
	}
}

func TestModule_Prune(t *testing.T) {
	t.Parallel()
	now := start.AddDate(0, 6, 0)
	reading := func(age time.Duration) agentlog.Reading {
		at := now.Add(-age)
		return agentlog.Reading{Window: agentlog.FiveHour, Utilization: 0.1, ResetsAt: at.Add(5 * time.Hour), At: at}
	}
	day := 24 * time.Hour

	t.Run("keeps the newest reading per window however old", func(t *testing.T) {
		t.Parallel()
		m, pool := openModule(t)
		if err := m.RecordStatusline(t.Context(), []agentlog.Reading{reading(200 * day)}); err != nil {
			t.Fatalf("RecordStatusline: %v", err)
		}
		if err := m.Prune(t.Context(), now); err != nil {
			t.Fatalf("Prune: %v", err)
		}
		if n := countRows(t, pool, "utilization_readings"); n != 1 {
			t.Errorf("readings after Prune = %d, want 1", n)
		}
	})

	t.Run("deletes readings past retention and keeps newer ones", func(t *testing.T) {
		t.Parallel()
		m, pool := openModule(t)
		old, mid, recent := reading(200*day), reading(80*day), reading(day)
		mid.Utilization, recent.Utilization = 0.2, 0.3
		if err := m.RecordStatusline(t.Context(), []agentlog.Reading{old, mid, recent}); err != nil {
			t.Fatalf("RecordStatusline: %v", err)
		}
		if err := m.Prune(t.Context(), now); err != nil {
			t.Fatalf("Prune: %v", err)
		}
		if n := countRows(t, pool, "utilization_readings"); n != 2 {
			t.Errorf("readings after Prune = %d, want 2", n)
		}
	})

	t.Run("deletes intervals past retention", func(t *testing.T) {
		t.Parallel()
		m, pool := openModule(t)
		if _, err := pool.Exec(t.Context(), `INSERT INTO utilization_intervals
			("window", start_at, end_at, utilization_start, utilization_end, weight_usd)
			VALUES ('five_hour', $1, $2, 0, 0.1, 1), ('five_hour', $3, $4, 0, 0.1, 1)`,
			now.Add(-21*day), now.Add(-20*day), now.Add(-2*day), now.Add(-day),
		); err != nil {
			t.Fatalf("seed intervals: %v", err)
		}
		if err := m.Prune(t.Context(), now); err != nil {
			t.Fatalf("Prune: %v", err)
		}
		if n := countRows(t, pool, "utilization_intervals"); n != 1 {
			t.Errorf("intervals after Prune = %d, want 1", n)
		}
	})
}

func TestModule_CostUSD(t *testing.T) {
	t.Parallel()
	st := cctest.Store(t)
	m := usage.New(cctest.Pool(st), nil)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	now := start.Add(12 * time.Hour)
	reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), now.Add(-time.Hour), 2)
	reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), now.Add(-6*time.Hour), 3)

	got, err := m.CostUSD(t.Context(), now)
	if err != nil {
		t.Fatalf("CostUSD: %v", err)
	}
	want := map[agentlog.Window]float64{agentlog.FiveHour: 2, agentlog.SevenDay: 5}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("CostUSD mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_Spend(t *testing.T) {
	t.Parallel()

	t.Run("omits a window below MinSamples", func(t *testing.T) {
		t.Parallel()
		m, _ := openModule(t)
		recordRuns(t, m, spend.MinSamples-1, t.TempDir())

		got, err := m.Spend(t.Context(), start.Add(24*time.Hour))
		if err != nil {
			t.Fatalf("Spend: %v", err)
		}
		if _, ok := got.Fits[agentlog.FiveHour]; ok {
			t.Errorf("Spend().Fits = %+v, want no five_hour result below MinSamples", got.Fits)
		}
		if _, ok := got.Readings[agentlog.SevenDay]; ok {
			t.Errorf("Spend().Readings = %+v, want no seven_day reading", got.Readings)
		}
	})

	t.Run("sums cc's own run cost per window span", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		m := usage.New(cctest.Pool(st), nil)
		reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
		now := start.Add(12 * time.Hour)
		reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), now.Add(-time.Hour), 2)
		reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), now.Add(-6*time.Hour), 3)

		got, err := m.Spend(t.Context(), now)
		if err != nil {
			t.Fatalf("Spend: %v", err)
		}
		want := map[agentlog.Window]float64{agentlog.FiveHour: 2, agentlog.SevenDay: 5}
		if diff := cmp.Diff(want, got.CCUSD); diff != "" {
			t.Errorf("Spend().CCUSD mismatch (-want +got):\n%s", diff)
		}
	})
}
