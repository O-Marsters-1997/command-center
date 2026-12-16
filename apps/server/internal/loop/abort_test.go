package loop_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

func conflictingAdvance(t *testing.T, repoPath string, store *storepkg.Store, f stackedFixture, at time.Time) string {
	t.Helper()
	gittest.Commit(t, f.childWorktree, "shared.txt", "the child's line\n")
	gittest.Run(t, repoPath, "push", "-q", "origin", "child")
	childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
	push := storepkg.Push{
		Ticket: derive.TicketURL(f.child.URL), Tip: derive.SHA(childTip), BaseSHA: derive.SHA(f.parentTip0),
		BaseBranch: "parent", At: at,
	}
	if err := store.RecordPush(t.Context(), push); err != nil {
		t.Fatalf("RecordPush(%q): %v", f.child.URL, err)
	}
	gittest.Commit(t, f.parentWorktree, "shared.txt", "the parent's line\n")
	gittest.Run(t, repoPath, "push", "-q", "origin", "parent")
	return gittest.Run(t, repoPath, "rev-parse", "refs/heads/parent")
}

type conflictFixture struct {
	f         stackedFixture
	loop      *loop.Loop
	server    *web.Server
	store     *storepkg.Store
	aliveRuns map[string]bool
}

func newConflictFixture(t *testing.T, root, repoPath string, at time.Time) conflictFixture {
	t.Helper()
	return newConflictFixtureWith(t, root, repoPath, at, runner.ProcessRunner{}, nil, 0)
}

func newConflictFixtureWith(
	t *testing.T, root, repoPath string, at time.Time, rn runner.Runner, verify []string, agents int,
) conflictFixture {
	t.Helper()
	store := openStore(t)
	f := newStackedFixture(t, repoPath, store, at)
	parentTip1 := conflictingAdvance(t, repoPath, store, f, at)
	childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
	aliveRuns := map[string]bool{}
	observe := func(ctx context.Context) (derive.Observation, error) {
		obs := baseObservation(f, parentTip1)
		for ticketURL, alive := range aliveRuns {
			obs.Runs[derive.TicketURL(ticketURL)] = derive.RunObservation{Alive: alive}
		}
		obs.PRs[branchRef("repo", "child")] = derive.PR{
			Number: 2, HeadRef: "child", State: derive.Open, HeadOid: derive.SHA(childTip),
			Checks: map[string]derive.CheckState{"CI": {Status: "COMPLETED", Conclusion: "SUCCESS"}},
		}
		obs.BranchTips[branchRef("repo", "child")] = derive.SHA(childTip)
		obs.Settings["repo"] = derive.RepoSettings{
			Stacking: true, Checks: verdict.Predicate{Success: "CI"}, VerifyCommand: verify,
		}
		mid, err := git.MidMerge(ctx, f.childWorktree)
		if err != nil {
			return derive.Observation{}, err
		}
		obs.MidMerge[branchRef("repo", "child")] = mid
		return obs, nil
	}
	cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
	cfg.MaxAgents = agents
	clock := fixedClock(at.Add(time.Minute))
	return conflictFixture{
		f: f, aliveRuns: aliveRuns, store: store,
		loop:   newLoop(store, observe, clock, cfg, ws, rn),
		server: openServer(store, clock, ""),
	}
}

func (c conflictFixture) tick(t *testing.T) {
	t.Helper()
	runOnce(t, c.loop)
}

func (c conflictFixture) midMerge(t *testing.T) bool {
	t.Helper()
	mid, err := git.MidMerge(t.Context(), c.f.childWorktree)
	if err != nil {
		t.Fatalf("MidMerge(%q): %v", c.f.childWorktree, err)
	}
	return mid
}

func TestAbort(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		verbs         []derive.Verb
		wantMidMerge  bool
		wantConflicts int
		wantState     string
	}{
		{name: "abort alone", verbs: []derive.Verb{derive.VerbAbort}, wantState: "Base moved", wantConflicts: 1},
		{
			name: "abort then refresh", verbs: []derive.Verb{derive.VerbAbort, derive.VerbRefresh},
			wantMidMerge: true, wantConflicts: 2, wantState: "Refresh conflicted",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root, repoPath := repoWithOrigin(t)
			c := newConflictFixture(t, root, repoPath, testAt)
			c.tick(t)
			c.tick(t)
			for _, verb := range tt.verbs {
				reconciletest.Verb(t, c.store, storepkg.VerbRequest{
					Ticket: c.f.child.URL, Verb: verb, At: testAt.Add(time.Hour),
				})
			}
			c.tick(t)
			c.tick(t)

			if got := c.midMerge(t); got != tt.wantMidMerge {
				t.Errorf("mid-merge = %v, want %v", got, tt.wantMidMerge)
			}
			if row := rowFor(t, c.server, c.f.child.URL); row.State != tt.wantState {
				t.Errorf("child state = %q, want %q", row.State, tt.wantState)
			}
			pending, err := c.store.PendingIntents(t.Context(), derive.VerbAbort)
			if err != nil {
				t.Fatalf("PendingVerbIntents(abort): %v", err)
			}
			if len(pending) != 0 {
				t.Errorf("PendingVerbIntents(abort) = %+v, want none", pending)
			}
			events := reconciletest.Events(t, c.store, "")
			conflicts := len(reconciletest.Events(t, c.store, "refresh_conflicted"))
			if !hasEvent(events, "merge_aborted", " aborted") || conflicts != tt.wantConflicts {
				t.Errorf("merge_aborted = %v, refresh_conflicted events = %d, want true and %d",
					hasEvent(events, "merge_aborted", " aborted"), conflicts, tt.wantConflicts)
			}
			if rec := intentOf(t, c.store, derive.VerbAbort); rec.Outcome != derive.IntentDone {
				t.Errorf("abort outcome = %q, want %q", rec.Outcome, derive.IntentDone)
			}
		})
	}

	t.Run("never touches a worktree with a live run", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		c := newConflictFixture(t, root, repoPath, testAt)
		c.tick(t)
		c.tick(t)
		c.aliveRuns[c.f.child.URL] = true
		reconciletest.Verb(t, c.store, storepkg.VerbRequest{
			Ticket: c.f.child.URL, Verb: derive.VerbAbort, At: testAt.Add(time.Hour),
		})
		c.tick(t)

		if !c.midMerge(t) {
			t.Error("mid-merge = false, want the live run's worktree untouched")
		}
		if !hasEvent(reconciletest.Events(t, c.store, ""), "merge_abort_failed", "a run is alive") {
			t.Error("Events() has no merge_abort_failed naming the live run")
		}
		rec := intentOf(t, c.store, derive.VerbAbort)
		if rec.Outcome != derive.IntentFailed || !strings.Contains(rec.Detail, "a run is alive") {
			t.Errorf("abort record = outcome %q, detail %q, want failed naming the live run", rec.Outcome, rec.Detail)
		}
	})
}
