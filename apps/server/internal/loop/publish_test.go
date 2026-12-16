package loop_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream/streamtest"
)

func TestLoop_RunOncePublishes(t *testing.T) {
	t.Parallel()
	published := &streamtest.Fake{}
	f := newLoopFixture(t, withPublisher(published))

	f.Tick(t)

	want := []stream.Topic{stream.Tick, stream.Tick, stream.Tick}
	if diff := cmp.Diff(want, published.Topics()); diff != "" {
		t.Errorf("topics published by one tick (-want +got):\n%s", diff)
	}
}

type countingReconciler struct {
	*reconcile.Module
	loads, frames int
}

func (c *countingReconciler) Load(ctx context.Context) (derive.Input, error) {
	c.loads++
	return c.Module.Load(ctx)
}

func (c *countingReconciler) Frame(
	ctx context.Context, now time.Time, obs, prev derive.Observation,
) (reconcile.Frame, error) {
	c.frames++
	return c.Module.Frame(ctx, now, obs, prev)
}

func TestLoop_RunOnceReads(t *testing.T) {
	t.Parallel()
	f := newLoopFixture(t)
	module := reconcile.New(f.Store, noSpend{}, config.Config{}, reconciletest.BuiltinSource())
	counting := &countingReconciler{Module: module}
	lp := newLoopWithDeps(f.Store, loop.Deps{
		Reconcile: counting, Observe: noOpObserveIn, Clock: fixedClock(testAt), Config: f.Cfg, Workspace: f.WS,
		Runner: runner.ProcessRunner{},
	})

	runOnce(t, lp)

	if counting.loads != 2 || counting.frames != 3 {
		t.Errorf("one pass made %d loads and %d frames, want 2 and 3", counting.loads, counting.frames)
	}
}
