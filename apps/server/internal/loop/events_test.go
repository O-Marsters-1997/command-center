package loop_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

func TestLoop_MergeFactSurvivesClearedMeta(t *testing.T) {
	t.Parallel()
	dsn := cctest.DSN(t)
	st, err := storepkg.OpenStore(dsn, storepkg.MaxOpenConns(4))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})
	raw, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open(pgx): %v", err)
	}
	t.Cleanup(func() {
		if err := raw.Close(); err != nil {
			t.Errorf("close raw database: %v", err)
		}
	})

	ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1"}
	reconciletest.Tickets(t, st, ticket)
	at := time.Date(2026, 8, 19, 9, 30, 0, 0, time.UTC)
	obs := derive.NewObservation(at)
	obs.PRs[ticket.Ref()] = derive.PR{Number: 41, State: derive.Merged, MergedAt: at}
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(pool.Close)
	lp := newLoopWithDeps(st, loop.Deps{
		Repos:     repos.New(pool, nil, nil, nil, nil),
		Reconcile: reconcile.New(st, usage.New(pool, nil), config.Config{}, reconciletest.BuiltinSource()),
		Observe:   func(context.Context, derive.Input) (derive.Observation, error) { return obs, nil },
		Clock:     loop.RealClock{}, Config: config.Config{}, Workspace: config.Workspace{}, Runner: runner.ProcessRunner{},
	})
	merges := func(t *testing.T) int {
		t.Helper()
		events, err := st.Events(t.Context())
		if err != nil {
			t.Fatalf("Events: %v", err)
		}
		n := 0
		for _, event := range events {
			if event.Kind == storepkg.EventPRMerged && event.TicketURL == ticket.URL {
				n++
			}
		}
		return n
	}

	if err := lp.RunOnce(t.Context()); err != nil {
		t.Fatalf("first RunOnce: %v", err)
	}
	if got := merges(t); got != 1 {
		t.Fatalf("pr_merged events after the first tick = %d, want 1", got)
	}
	if _, err := raw.ExecContext(t.Context(), "DELETE FROM meta"); err != nil {
		t.Fatalf("DELETE FROM meta: %v", err)
	}
	if err := lp.RunOnce(t.Context()); err != nil {
		t.Fatalf("RunOnce after clearing meta: %v", err)
	}
	if got := merges(t); got != 1 {
		t.Errorf("pr_merged events after clearing meta = %d, want the merge fact to survive with 1", got)
	}
}
