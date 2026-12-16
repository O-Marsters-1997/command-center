package loop_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

const fixRounds = 2

type recordingNotifier struct{ titles []string }

func (n *recordingNotifier) Notify(_ context.Context, title, _ string) error {
	n.titles = append(n.titles, title)
	return nil
}

func (f *pushFixture) seedAutoCIFailed(t *testing.T, autoRounds int) {
	t.Helper()
	for i := range autoRounds {
		if _, _, err := f.Store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
			Ticket: f.Ticket.URL, Kind: derive.RunKindFollowUp, BaselineSHA: "older-tip", PromptHash: "h",
			Workflow: fixRef, Input: workflow.Input{Kind: workflow.InputCILog, Key: fmt.Sprintf("older-%d", i)},
		}); err != nil {
			t.Fatalf("InsertRunSkeleton: %v", err)
		}
	}
	dispositionAsPushedUnder(t, f.Store, f.Ticket.URL, testAt, fixRef)
	pinFixWorkflow(t, f.Store, f.Ticket.URL, testAt)
	reconciletest.Pushed(t, f.Store, reconciletest.PushedOpts{
		URL: f.Ticket.URL, Tip: "cc-1-tip", Base: "main", BaseTip: "main-tip", At: testAt,
	})
	checks := map[string]derive.CheckState{
		"CI": {Status: "COMPLETED", Conclusion: "FAILURE", DetailsURL: ghtest.FailedRunURL, Attempt: 2},
	}
	*f.Obs = draftConsumerPR(derive.Merged, checks, "cc-1-tip")
	f.Obs.Worktrees = map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.Worktree}
}

func TestAutoFollowUp_CIFailed(t *testing.T) {
	t.Parallel()

	t.Run("starts one follow-up with the failed log and never a second for the same tip", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.Forge.Seed(ghtest.Seed{Logs: map[string]string{ghtest.FailedRunURL: "boom\n"}})
		f.seedAutoCIFailed(t, 0)
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)
		f.reset(testAt, fake)
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 {
			t.Fatalf("spawns across two ticks and a restart = %d, want 1", len(spawns))
		}
		if !strings.Contains(spawns[0].Prompt, "boom") {
			t.Errorf("prompt = %q, want it to carry the failed log", spawns[0].Prompt)
		}
		if !strings.Contains(spawns[0].Prompt, "## Failed CI") {
			t.Errorf("prompt = %q, want the factory's CI input section", spawns[0].Prompt)
		}
		in, err := f.Store.PlanInput(t.Context())
		if err != nil {
			t.Fatalf("PlanInput: %v", err)
		}
		if got := in.FedTips[derive.TicketURL(f.Ticket.URL)]; got != "cc-1-tip" {
			t.Errorf("fed tip = %q, want cc-1-tip", got)
		}
	})

	t.Run("notifies once on parking, across ticks and a restart", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAutoCIFailed(t, fixRounds)
		notes := &recordingNotifier{}
		f.reset(testAt, &runnertest.Runner{}, loop.WithNotifier(notes))
		f.tick(t)
		f.tick(t)
		f.reset(testAt, &runnertest.Runner{}, loop.WithNotifier(notes))
		f.tick(t)

		if len(notes.titles) != 1 {
			t.Errorf("notifications = %v, want exactly one", notes.titles)
		}
		if got := len(reconciletest.Events(t, f.Store, storepkg.EventParked)); got != 1 {
			t.Errorf("parked events = %d, want 1", got)
		}
	})

	t.Run("starts nothing once the rounds are spent", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAutoCIFailed(t, fixRounds)
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		if got := len(fake.Spawns()); got != 0 {
			t.Errorf("spawns = %d, want 0", got)
		}
	})
}
