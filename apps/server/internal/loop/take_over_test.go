package loop_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestTakeOver(t *testing.T) {
	t.Parallel()

	f := newRunFixture(t)
	f.spawn(t, 4242, f.baseline, "/state/runs/1.jsonl")
	reconciletest.Verb(t, f.store, storepkg.VerbRequest{
		Ticket: f.ticket.URL, Verb: derive.VerbTakeOver, At: testAt.Add(time.Second),
	})
	fake := &runnertest.Runner{}
	fake.Run(4242)
	f.tick(t, f.worktreeObs(), fake)

	if diff := cmp.Diff([]int{4242}, fake.Canceled()); diff != "" {
		t.Errorf("canceled mismatch (-want +got):\n%s", diff)
	}
	taken, err := f.store.Taken(t.Context())
	if err != nil {
		t.Fatalf("Taken: %v", err)
	}
	if _, ok := taken[derive.TicketURL(f.ticket.URL)]; !ok {
		t.Fatalf("Taken() = %v, want %s taken", taken, f.ticket.URL)
	}

	reconciletest.Verb(t, f.store, storepkg.VerbRequest{
		Ticket: f.ticket.URL, Verb: derive.VerbHandBack, At: testAt.Add(2 * time.Second),
	})
	f.tick(t, f.worktreeObs(), fake)

	taken, err = f.store.Taken(t.Context())
	if err != nil {
		t.Fatalf("Taken after hand-back: %v", err)
	}
	if len(taken) != 0 {
		t.Errorf("Taken() after hand-back = %v, want none", taken)
	}
}
