package loop_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

type failingFailedLog struct{ *ghtest.Forge }

func (f failingFailedLog) FailedLog(_ context.Context, repo, detailsURL string) (string, error) {
	f.Record(ghtest.Call{Method: "FailedLog", Repo: repo, URL: detailsURL})
	return "", fmt.Errorf("fake gh: run view failed: %w", errForge)
}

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

func TestFollowUpCILog(t *testing.T) {
	t.Parallel()

	t.Run("carries the failed log into the spawn", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.Forge.Seed(ghtest.Seed{Logs: map[string]string{ghtest.FailedRunURL: "build broke: undefined x\n"}})
		f.seedCIFailed(t, ghtest.FailedRunURL)
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 || !strings.Contains(spawns[0].Prompt, "undefined x") {
			t.Fatalf("spawns = %+v, want one whose prompt carries the failed log", spawns)
		}
		if got := reconciletest.Events(t, f.Store, "ci_log_unavailable"); len(got) != 0 {
			t.Errorf("ci_log_unavailable events = %+v, want none", got)
		}
	})

	t.Run("spawns and says so when the log cannot be fetched", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedCIFailed(t, ghtest.FailedRunURL)
		fake := &runnertest.Runner{}
		f.reset(testAt, fake, loop.WithForge(failingFailedLog{f.Forge}))
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 || !strings.Contains(spawns[0].Prompt, "could not be retrieved") {
			t.Fatalf("spawns = %+v, want one whose prompt says the log was unavailable", spawns)
		}
		events := reconciletest.Events(t, f.Store, "ci_log_unavailable")
		if len(events) != 1 || !strings.Contains(events[0].Detail, "CI") ||
			!strings.Contains(events[0].Detail, fmt.Sprint(errForge)) {
			t.Errorf("ci_log_unavailable events = %+v, want one naming the check and the error", events)
		}
	})

	t.Run("spawns and says so when the check has no Actions run id", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedCIFailed(t, "https://example.com/status/1")
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 || !strings.Contains(spawns[0].Prompt, "could not be retrieved") {
			t.Fatalf("spawns = %+v, want one whose prompt says the log was unavailable", spawns)
		}
		if got := reconciletest.Events(t, f.Store, "ci_log_unavailable"); len(got) != 1 {
			t.Errorf("ci_log_unavailable events = %+v, want one", got)
		}
	})

	t.Run("a follow-up from any other state fetches no log", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: "tidy up", At: testAt,
		})
		f.reset(testAt, &runnertest.Runner{})
		f.tick(t)

		if got := f.Forge.Calls("FailedLog"); len(got) != 0 {
			t.Errorf("FailedLog calls = %+v, want none", got)
		}
	})
}
