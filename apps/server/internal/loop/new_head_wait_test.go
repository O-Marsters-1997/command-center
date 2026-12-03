package loop_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestNewHeadRestartsTheWait(t *testing.T) {
	t.Parallel()
	f := newPushFixture(t)
	dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
	reconciletest.Pushed(t, f.Store, reconciletest.PushedOpts{
		URL: f.Ticket.URL, Tip: "cc-1-tip", Base: "main", BaseTip: "main-tip", At: testAt,
	})
	ref := branchRef("repo", "cc-1")
	ticks := func() int {
		t.Helper()
		return int(planInput(t, f.Store).Verdict.CheckingFor[derive.TicketURL(f.Ticket.URL)] / storepkg.TickPeriod)
	}
	observeHead := func(head string) {
		*f.Obs = draftConsumerPR(derive.Merged, nil, head)
		f.Obs.HeadDescends = map[derive.BranchRef]bool{ref: true}
		f.tick(t)
	}

	observeHead("hand-fix-1")
	observeHead("hand-fix-1")
	if got := ticks(); got != 1 {
		t.Fatalf("checking ticks after a head held for two observations = %d, want 1", got)
	}
	observeHead("hand-fix-2")
	if got := ticks(); got != 0 {
		t.Errorf("checking ticks after a new descendant head = %d, want 0", got)
	}
}
