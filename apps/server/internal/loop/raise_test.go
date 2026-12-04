package loop_test

import (
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func (f *pushFixture) awaitingPR(t *testing.T) {
	t.Helper()
	f.seedAgentPush(t)
	f.Obs.Settings = map[string]derive.RepoSettings{"repo": {Raise: derive.RaiseManual}}
	f.tick(t)
}

func (f *pushFixture) raise(t *testing.T, tip string) int64 {
	t.Helper()
	id, err := f.Store.Raise(t.Context(), derive.TicketURL(f.Ticket.URL), derive.SHA(tip), testAt.Add(time.Second))
	if err != nil {
		t.Fatalf("Raise: %v", err)
	}
	return id
}

func TestRaise(t *testing.T) {
	t.Parallel()

	t.Run("pushes the reviewed tip and opens the PR", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.awaitingPR(t)
		if got := openPRs(t, f.Forge); len(got) != 0 {
			t.Fatalf("PRs while awaiting PR = %+v, want none", got)
		}
		tip := f.head(t, f.Worktree, "HEAD")
		id := f.raise(t, tip)
		f.tick(t)

		if got := f.head(t, f.Origin, "refs/heads/cc-1"); got != tip {
			t.Errorf("origin cc-1 = %s, want the reviewed tip %s", got, tip)
		}
		if _, ok := openPRs(t, f.Forge)["cc-1"]; !ok {
			t.Error("forge has no PR on cc-1 after raise, want one")
		}
		consumed, err := f.Store.IntentConsumed(t.Context(), id)
		if err != nil || !consumed {
			t.Errorf("IntentConsumed(%d) = %v, %v, want true", id, consumed, err)
		}
	})

	t.Run("a stale tip pushes nothing and records the refusal", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.awaitingPR(t)
		reviewed := f.head(t, f.Worktree, "HEAD")
		gittest.Commit(t, f.Worktree, "later.txt", "a follow-up landed\n")
		id := f.raise(t, reviewed)
		f.tick(t)

		if gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Error("origin has cc-1, want nothing pushed for a stale raise")
		}
		if got := openPRs(t, f.Forge); len(got) != 0 {
			t.Errorf("PRs after stale raise = %+v, want none", got)
		}
		events := reconciletest.Events(t, f.Store, storepkg.EventRaiseRefused)
		if !hasEvent(events, storepkg.EventRaiseRefused, "tip has moved") {
			t.Error("no raise_refused event naming the moved tip")
		}
		consumed, err := f.Store.IntentConsumed(t.Context(), id)
		if err != nil || !consumed {
			t.Errorf("IntentConsumed(%d) = %v, %v, want true", id, consumed, err)
		}
	})

	t.Run("a tip that moved after it was observed pushes nothing", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.awaitingPR(t)
		reviewed := f.head(t, f.Worktree, "HEAD")
		f.Obs.LocalTips = map[derive.BranchRef]derive.SHA{branchRef("repo", "cc-1"): derive.SHA(reviewed)}
		gittest.Commit(t, f.Worktree, "later.txt", "moved within the pass\n")
		f.raise(t, reviewed)
		f.tick(t)

		if gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Error("origin has cc-1, want nothing pushed when the tip moved after observation")
		}
		events := reconciletest.Events(t, f.Store, storepkg.EventRaiseRefused)
		if !hasEvent(events, storepkg.EventRaiseRefused, "tip has moved") {
			t.Error("no raise_refused event naming the moved tip")
		}
	})
}
