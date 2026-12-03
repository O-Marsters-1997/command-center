package loop_test

import (
	"context"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestRecordStageEvents(t *testing.T) {
	t.Parallel()
	ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "owner/cc-sandbox", Branch: "cc-1-first"}
	ctx := t.Context()
	store := openStore(t)
	if err := store.UpsertTickets(ctx, []storepkg.Ticket{ticket}); err != nil {
		t.Fatalf("UpsertTickets: %v", err)
	}
	lp := newLoop(store, func(context.Context) (derive.Observation, error) { return derive.Observation{}, nil },
		fixedClock(testAt), config.Config{}, config.Workspace{}, runner.ProcessRunner{})
	for tick := range 3 {
		if err := lp.RunOnce(ctx); err != nil {
			t.Fatalf("RunOnce tick %d: %v", tick, err)
		}
		if got := len(reconciletest.Events(t, store, storepkg.EventStageEntered)); got != 1 {
			t.Errorf("stage_entered events after tick %d = %d, want 1", tick, got)
		}
	}
}
