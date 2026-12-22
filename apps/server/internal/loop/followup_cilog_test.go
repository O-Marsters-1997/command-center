package loop_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func (f *pushFixture) seedCIFailed(t *testing.T, detailsURL string) {
	t.Helper()
	dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
	reconciletest.Pushed(t, f.Store, reconciletest.PushedOpts{
		URL: f.Ticket.URL, Tip: "cc-1-tip", Base: "main", BaseTip: "main-tip", At: testAt,
	})
	checks := map[string]derive.CheckState{
		"CI": {Status: "COMPLETED", Conclusion: "FAILURE", DetailsURL: detailsURL},
	}
	*f.Obs = draftConsumerPR(derive.Merged, checks, "cc-1-tip")
	f.Obs.Worktrees = map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.Worktree}
	reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
		Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: "fix the failing test", At: testAt,
	})
}

func TestFollowUp_NoCILog(t *testing.T) {
	t.Parallel()

	f := newPushFixture(t)
	f.Forge.Seed(ghtest.Seed{Logs: map[string]string{ghtest.FailedRunURL: "build broke: undefined x\n"}})
	f.seedCIFailed(t, ghtest.FailedRunURL)
	fake := &runnertest.Runner{}
	f.reset(testAt, fake)
	f.tick(t)

	spawns := fake.Spawns()
	if len(spawns) != 1 || !strings.Contains(spawns[0].Prompt, "fix the failing test") {
		t.Fatalf("spawns = %+v, want one whose prompt carries the owner's message", spawns)
	}
	if strings.Contains(spawns[0].Prompt, "undefined x") {
		t.Errorf("prompt = %q, want no CI log", spawns[0].Prompt)
	}
	if got := f.Forge.Calls("FailedLog"); len(got) != 0 {
		t.Errorf("FailedLog calls = %+v, want none", got)
	}
	passes, err := f.Store.PassRuns(t.Context())
	if err != nil {
		t.Fatalf("PassRuns(): %v", err)
	}
	runs := passes[derive.TicketURL(f.Ticket.URL)]
	want := reconcile.Cause{Kind: workflow.CauseInput, Input: reconcile.InputMessage}
	if got := runs[len(runs)-1].Cause; got != want {
		t.Errorf("follow-up cause = %+v, want %+v", got, want)
	}
}
