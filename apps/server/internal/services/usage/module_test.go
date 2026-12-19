package usage_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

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

func fiveHourReading(i int) spend.Reading {
	at := start.Add(time.Duration(i) * time.Hour)
	return spend.Reading{
		Window: spend.FiveHour, Utilization: float64(i) * 0.02, ResetsAt: at.Add(5 * time.Hour), At: at,
	}
}

func hourlyRequests(n int) []spend.Request {
	var requests []spend.Request
	for i := range n {
		requests = append(requests, spend.Request{
			At: start.Add(time.Duration(i)*time.Hour + 30*time.Minute), Model: "claude-sonnet-5", Input: 1_000_000,
		})
	}
	return requests
}

func local(requests []spend.Request) func(from, to time.Time) ([]spend.Request, error) {
	return func(from, to time.Time) ([]spend.Request, error) {
		var out []spend.Request
		for _, r := range requests {
			if !r.At.Before(from) && r.At.Before(to) {
				out = append(out, r)
			}
		}
		return out, nil
	}
}

func recordRuns(t *testing.T, m *usage.Module, n int, requests []spend.Request) {
	t.Helper()
	for i := range n {
		if err := m.RecordRun(t.Context(), []spend.Reading{fiveHourReading(i)}, local(requests)); err != nil {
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
		recordRuns(t, m, 6, hourlyRequests(5))

		got, err := m.Spend(t.Context(), start.Add(6*time.Hour))
		if err != nil {
			t.Fatalf("Spend: %v", err)
		}
		fit, ok := got.Fits[spend.FiveHour]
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
		if err := m.RecordRun(t.Context(), nil, local(nil)); err != nil {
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

	requests := local([]spend.Request{{At: first.At.Add(time.Minute), Model: "claude-sonnet-5", Input: 1_000_000}})

	for _, step := range []struct {
		name          string
		reading       spend.Reading
		wantRow       int
		wantIntervals int
		wantAt        time.Time
	}{
		{"first reading is recorded", first, 1, 0, first.At},
		{"a repeat is skipped", repeat, 1, 0, first.At},
		{"a changed utilization closes an interval the fit can weigh", changed, 2, 1, changed.At},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := m.RecordStatusline(t.Context(), []spend.Reading{step.reading}, requests); err != nil {
				t.Fatalf("RecordStatusline: %v", err)
			}
			if n := countRows(t, pool, "utilization_readings"); n != step.wantRow {
				t.Errorf("readings = %d, want %d", n, step.wantRow)
			}
			var weighed float64
			err := pool.QueryRow(t.Context(), "SELECT COALESCE(sum(weight_usd), 0) FROM utilization_intervals").Scan(&weighed)
			if err != nil {
				t.Fatalf("read interval weight: %v", err)
			}
			if n := countRows(t, pool, "utilization_intervals"); n != step.wantIntervals {
				t.Errorf("intervals = %d, want %d", n, step.wantIntervals)
			}
			if step.wantIntervals > 0 && weighed <= 0 {
				t.Errorf("interval weight = %v, want the request inside it weighed", weighed)
			}
			got, err := m.Spend(t.Context(), start)
			if err != nil {
				t.Fatalf("Spend: %v", err)
			}
			if at := got.Readings[spend.FiveHour].At; !at.Equal(step.wantAt) {
				t.Errorf("latest reading at %s, want %s", at, step.wantAt)
			}
		})
	}
}

func TestModule_Prune(t *testing.T) {
	t.Parallel()
	now := start.AddDate(0, 6, 0)
	reading := func(age time.Duration) spend.Reading {
		at := now.Add(-age)
		return spend.Reading{Window: spend.FiveHour, Utilization: 0.1, ResetsAt: at.Add(5 * time.Hour), At: at}
	}
	day := 24 * time.Hour

	t.Run("keeps the newest reading per window however old", func(t *testing.T) {
		t.Parallel()
		m, pool := openModule(t)
		if err := m.RecordStatusline(t.Context(), []spend.Reading{reading(200 * day)}, local(nil)); err != nil {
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
		if err := m.RecordStatusline(t.Context(), []spend.Reading{old, mid, recent}, local(nil)); err != nil {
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
	want := map[spend.Window]float64{spend.FiveHour: 2, spend.SevenDay: 5}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("CostUSD mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_Spend(t *testing.T) {
	t.Parallel()

	t.Run("omits a window below MinSamples", func(t *testing.T) {
		t.Parallel()
		m, _ := openModule(t)
		recordRuns(t, m, spend.MinSamples-1, nil)

		got, err := m.Spend(t.Context(), start.Add(24*time.Hour))
		if err != nil {
			t.Fatalf("Spend: %v", err)
		}
		if _, ok := got.Fits[spend.FiveHour]; ok {
			t.Errorf("Spend().Fits = %+v, want no five_hour result below MinSamples", got.Fits)
		}
		if _, ok := got.Readings[spend.SevenDay]; ok {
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
		want := map[spend.Window]float64{spend.FiveHour: 2, spend.SevenDay: 5}
		if diff := cmp.Diff(want, got.CCUSD); diff != "" {
			t.Errorf("Spend().CCUSD mismatch (-want +got):\n%s", diff)
		}
	})
}
