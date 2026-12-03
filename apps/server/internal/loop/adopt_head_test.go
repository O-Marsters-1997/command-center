package loop_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func TestAdoptHead(t *testing.T) {
	t.Parallel()

	t.Run("records the live head as the pushed tip and consumes the intent", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		reconciletest.Pushed(t, f.Store, reconciletest.PushedOpts{
			URL: f.Ticket.URL, Tip: "cc-1-tip", Base: "main", BaseTip: "main-tip", At: testAt,
		})
		*f.Obs = draftConsumerPR(derive.Merged, nil, "forced-head")
		id := reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbAdoptHead, At: testAt,
		})
		f.tick(t)

		if got := f.pushedTip(t); got != "forced-head" {
			t.Errorf("pushed tip after adopt-head = %q, want the live head", got)
		}
		consumed, err := f.Store.IntentConsumed(t.Context(), id)
		if err != nil || !consumed {
			t.Errorf("IntentConsumed(%d) = %v, %v, want true", id, consumed, err)
		}
	})
}
