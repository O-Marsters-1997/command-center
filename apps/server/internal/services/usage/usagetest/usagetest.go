package usagetest

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	usagestore "github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/store"
)

func Readings(tb testing.TB, pool *pgxpool.Pool, readings ...agentlog.Reading) {
	tb.Helper()
	if err := usagestore.New(pool).RecordReadings(tb.Context(), readings); err != nil {
		tb.Fatalf("seed readings: %v", err)
	}
}

type RunCall struct {
	Readings    []agentlog.Reading
	ProjectsDir string
}

type Recorder struct {
	mu     sync.Mutex
	runs   []RunCall
	prunes []time.Time
}

func (r *Recorder) RecordRun(_ context.Context, readings []agentlog.Reading, projectsDir string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.runs = append(r.runs, RunCall{Readings: readings, ProjectsDir: projectsDir})
	return nil
}

func (r *Recorder) Prune(_ context.Context, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.prunes = append(r.prunes, now)
	return nil
}

func (r *Recorder) Runs() []RunCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]RunCall(nil), r.runs...)
}

func (r *Recorder) Prunes() []time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Time(nil), r.prunes...)
}
