package loop_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func mergeParentIntoMain(t *testing.T, repoPath string) {
	t.Helper()
	gittest.Run(t, repoPath, "push", "-q", "origin", "parent:main")
	gittest.Run(t, repoPath, "push", "-q", "origin", "--delete", "parent")
	gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
}

func mergedObservation(f stackedFixture, childBaseRef string) derive.Observation {
	obs := baseObservation(f, "")
	obs.PRs[branchRef("repo", "parent")] = derive.PR{Number: 1, HeadRef: "parent", BaseRef: "main", State: derive.Merged}
	obs.PRs[branchRef("repo", "child")] = derive.PR{
		Number: 2, HeadRef: "child", BaseRef: childBaseRef, State: derive.Open,
	}
	delete(obs.BranchTips, branchRef("repo", "parent"))
	return obs
}

func advanceMain(t *testing.T, root, relPath, contents string) {
	t.Helper()
	clone := cloneForCommit(t, root, "main-clone")
	gittest.Commit(t, clone, relPath, contents)
	gittest.Run(t, clone, "push", "-q", "origin", "HEAD:main")
}

func cloneForCommit(t *testing.T, root, name string) string {
	t.Helper()
	clone := filepath.Join(t.TempDir(), name)
	gittest.Run(t, ".", "clone", "-q", filepath.Join(root, "remote.git"), clone)
	for key, value := range map[string]string{
		"user.name": "t", "user.email": "t@example.com", "commit.gpgsign": "false",
	} {
		gittest.Run(t, clone, "config", "--local", key, value)
	}
	return clone
}

func squashParentIntoMain(t *testing.T, root, repoPath string) {
	t.Helper()
	clone := cloneForCommit(t, root, "squash-clone")
	gittest.Run(t, clone, "merge", "-q", "--squash", "origin/parent")
	gittest.Run(t, clone, "commit", "-q", "-m", "the parent's work (#1)")
	gittest.Run(t, clone, "push", "-q", "origin", "HEAD:main")
	gittest.Run(t, repoPath, "push", "-q", "origin", "--delete", "parent")
	gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
}

func forgeWithChildPR() *ghtest.Forge {
	forge := &ghtest.Forge{}
	forge.Seed(ghtest.Seed{PRs: []gh.PR{{Number: 2, HeadRef: "child", BaseRef: "parent", State: gh.Open}}})
	return forge
}

func isAncestor(t *testing.T, repoPath, commit, ref string) bool {
	t.Helper()
	ancestor, err := git.Ancestor(t.Context(), repoPath, commit, ref)
	if err != nil {
		t.Fatalf("Ancestor(%s, %s): %v", commit, ref, err)
	}
	return ancestor
}

func TestRetarget(t *testing.T) {
	t.Parallel()

	for _, childBaseRef := range []string{"parent", "main"} {
		t.Run("github has it on "+childBaseRef, func(t *testing.T) {
			t.Parallel()
			root, repoPath := repoWithOrigin(t)
			forge := forgeWithChildPR()
			store := openStore(t)
			at := testAt

			f := newStackedFixture(t, repoPath, store, at)
			childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
			mergeParentIntoMain(t, repoPath)
			mainSHA := gittest.Run(t, repoPath, "rev-parse", "origin/main")

			obs := mergedObservation(f, childBaseRef)
			observe := func(context.Context) (derive.Observation, error) { return obs, nil }
			cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
			lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{},
				loop.WithForge(forge))
			runOnce(t, lp)

			want := []ghtest.Call{{Method: "Edit", Repo: repoPath, Branch: "child", Base: "main"}}
			if diff := cmp.Diff(want, forge.Calls("Edit")); diff != "" {
				t.Errorf("Edit calls mismatch (-want +got):\n%s", diff)
			}

			pushes := planInput(t, store).Verdict.PushRows
			row := pushes[derive.TicketURL(f.child.URL)]
			if row.BaseBranch != "main" {
				t.Errorf("child's recorded base = %q, want main", row.BaseBranch)
			}
			if string(row.PushedTip) != childTip {
				t.Errorf("child's recorded pushed tip = %q, want %q unchanged: nothing was pushed",
					row.PushedTip, childTip)
			}
			if string(row.BaseSHAAtPush) != mainSHA {
				t.Errorf("child's recorded base sha = %q, want origin/main's tip %q", row.BaseSHAAtPush, mainSHA)
			}

			events := reconciletest.Events(t, store, "")
			if !hasEvent(events, "retargeted", "child") {
				t.Errorf("events = %+v, want a retargeted event naming the child's branch", events)
			}
			if hasEvent(events, "pushed", "") {
				t.Errorf("events = %+v, want no pushed event: the same pushed tip against a new base "+
					"must leave Snapshot.Pushable selecting nothing", events)
			}
		})
	}

	t.Run("a second tick over a retargeted row appends no duplicate push row", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		mergeParentIntoMain(t, repoPath)

		obs := mergedObservation(f, "main")
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)

		firstTick := at.Add(time.Minute)
		runOnce(t, newLoop(store, observe, fixedClock(firstTick), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge)))
		runOnce(t, newLoop(store, observe, fixedClock(at.Add(time.Hour)), cfg, ws, runner.ProcessRunner{},
			loop.WithForge(forge)))

		pushes := planInput(t, store).Verdict.PushRows
		if got := pushes[derive.TicketURL(f.child.URL)].PushedAt; !got.Equal(firstTick) {
			t.Errorf("child's latest push row is stamped %s, want the first tick's %s: an unchanged base "+
				"must not append a second row", got, firstTick)
		}
		if got := forge.Calls("Edit"); len(got) != 1 {
			t.Errorf("forge Edit calls = %+v, want exactly one: the recorded base is already main", got)
		}
	})

	t.Run("refresh on a retargeted row merges origin/main, never the deleted parent", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		mergeParentIntoMain(t, repoPath)

		obs := mergedObservation(f, "main")
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		advanceMain(t, root, "main-fix.txt", "someone else's landed work\n")
		gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
		reconciletest.Verb(t, store,
			storepkg.VerbRequest{Ticket: f.child.URL, Verb: derive.VerbRefresh, At: at.Add(time.Hour)})
		runOnce(t, lp)

		if _, err := os.Stat(filepath.Join(f.childWorktree, "main-fix.txt")); err != nil {
			t.Errorf("child worktree does not contain main's later commit after refresh: %v", err)
		}
		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refreshed", "merged origin/child then origin/main") {
			t.Errorf("events = %+v, want a refreshed event naming origin/main, never the deleted parent", events)
		}
	})

	t.Run("a failed retarget is recorded and retried next tick", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		mergeParentIntoMain(t, repoPath)

		obs := mergedObservation(f, "parent")
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{},
			loop.WithForge(failingEdit{forge}))
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "retarget_failed", "forge refused") {
			t.Errorf("events = %+v, want a retarget_failed event naming gh's own refusal", events)
		}
		if hasEvent(events, "retargeted", "") {
			t.Errorf("events = %+v, want no retargeted event: gh refused", events)
		}

		pushes := planInput(t, store).Verdict.PushRows
		if got := pushes[derive.TicketURL(f.child.URL)].BaseBranch; got != "parent" {
			t.Errorf("child's recorded base = %q, want parent unchanged: only a successful edit records one", got)
		}

		runOnce(t, lp)
		if got := forge.Calls("Edit"); len(got) != 2 {
			t.Errorf("forge Edit calls over two ticks = %+v, want two: a refused retarget is retried", got)
		}
	})

	t.Run("a retarget onto main whose content conflicts ends refresh_conflicted", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		gittest.Commit(t, f.childWorktree, "parent.txt", "the child's rewrite\n")
		gittest.Run(t, repoPath, "push", "-q", "origin", "child")
		childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
		push := storepkg.Push{
			Ticket: derive.TicketURL(f.child.URL), Tip: derive.SHA(childTip), BaseSHA: derive.SHA(f.parentTip0),
			BaseBranch: "parent", At: at,
		}
		if err := store.RecordPush(t.Context(), push); err != nil {
			t.Fatalf("RecordPush(%q): %v", f.child.URL, err)
		}

		mergeParentIntoMain(t, repoPath)
		advanceMain(t, root, "parent.txt", "main's own rewrite\n")
		gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
		mainSHA := gittest.Run(t, repoPath, "rev-parse", "origin/main")

		obs := mergedObservation(f, "parent")
		obs.BranchTips[branchRef("repo", derive.DefaultBaseBranch)] = derive.SHA(mainSHA)
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refresh_conflicted", "") {
			t.Errorf("events = %+v, want a refresh_conflicted event: retargeting onto main must merge main, "+
				"and this child's parent.txt conflicts with main's own", events)
		}
		if hasEvent(events, "refreshed", "") {
			t.Errorf("events = %+v, want no refreshed event: the merge conflicted", events)
		}

		mid, err := git.MidMerge(t.Context(), f.childWorktree)
		if err != nil {
			t.Fatalf("MidMerge(%q): %v", f.childWorktree, err)
		}
		if !mid {
			t.Errorf("child worktree is not left mid-merge, so the next tick's observation cannot derive " +
				"refresh_conflicted and the board falls back to the pull request's own verdict")
		}
	})

	t.Run("a squash-merged parent is restacked away instead of merged back", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
		squashParentIntoMain(t, root, repoPath)
		mainSHA := gittest.Run(t, repoPath, "rev-parse", "origin/main")

		obs := mergedObservation(f, "parent")
		obs.PRs[branchRef("repo", "parent")] = derive.PR{
			Number: 1, HeadRef: "parent", BaseRef: "main", State: derive.Merged, HeadOid: derive.SHA(f.parentTip0),
		}
		obs.BranchTips[branchRef("repo", derive.DefaultBaseBranch)] = derive.SHA(mainSHA)
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "restacked", "restacked onto origin/main") {
			t.Fatalf("events = %+v, want a restacked event naming a restack onto origin/main", events)
		}
		if hasEvent(events, "refresh_conflicted", "") {
			t.Errorf("events = %+v, want no conflict: dropping the parent's commits is what avoids it", events)
		}

		if got := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD^"); got != mainSHA {
			t.Errorf("child's parent commit = %q, want main's squash %q: the branch sits on main now", got, mainSHA)
		}
		if isAncestor(t, f.childWorktree, f.parentTip0, "HEAD") {
			t.Errorf("the parent's own commit %s is still in the child's history; the squash already "+
				"carries that work, so replaying it is exactly what conflicts", f.parentTip0)
		}
		for _, name := range []string{"parent.txt", "child.txt"} {
			if _, err := os.Stat(filepath.Join(f.childWorktree, name)); err != nil {
				t.Errorf("child worktree is missing %s after the restack: %v", name, err)
			}
		}

		runOnce(t, lp)
		local := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")
		remote := gittest.Run(t, repoPath, "rev-parse", "origin/child")
		if remote != local {
			t.Errorf("origin/child = %q, want the restacked tip %q (it was %q before the restack)",
				remote, local, childTip)
		}
	})

	t.Run("a base branch rewritten under a row is restacked onto, not merged back", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		gittest.Commit(t, f.parentWorktree, "parent.txt", "the parent's reworked take\n")
		gittest.Run(t, f.parentWorktree, "reset", "-q", "--hard", "HEAD~2")
		gittest.Commit(t, f.parentWorktree, "parent.txt", "the parent's reworked take\n")
		gittest.Run(t, repoPath, "push", "-q", "--force", "origin", "parent")
		gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
		newParentTip := gittest.Run(t, repoPath, "rev-parse", "origin/parent")

		obs := baseObservation(f, newParentTip)
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "restacked", "restacked onto origin/parent") {
			t.Fatalf("events = %+v, want a restacked event naming a restack onto origin/parent", events)
		}
		if isAncestor(t, f.childWorktree, f.parentTip0, "HEAD") {
			t.Errorf("the parent's pre-rewrite tip %s is still in the child's history, so the child "+
				"carries both takes on parent.txt", f.parentTip0)
		}
		if got := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD^"); got != newParentTip {
			t.Errorf("child's parent commit = %q, want the parent's rewritten tip %q", got, newParentTip)
		}
	})

	t.Run("a rewrite the app did not perform is never force-pushed", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		remoteBefore := gittest.Run(t, repoPath, "rev-parse", "origin/child")

		gittest.Run(t, f.childWorktree, "reset", "-q", "--hard", "HEAD~1")
		gittest.Commit(t, f.childWorktree, "child.txt", "the child's second thoughts\n")

		obs := baseObservation(f, f.parentTip0)
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		if got := gittest.Run(t, repoPath, "rev-parse", "origin/child"); got != remoteBefore {
			t.Errorf("origin/child = %q, want %q untouched: the app never rewrote this branch, so the "+
				"commit that was there is the agent's to account for, not the app's to discard", got, remoteBefore)
		}
		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "push_failed", "") {
			t.Errorf("events = %+v, want a push_failed event: a diverged branch the app did not restack "+
				"is a human's problem", events)
		}
	})

	t.Run("a conflicted restack still licenses the lease after a hand resolution", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		gittest.Commit(t, f.childWorktree, "parent.txt", "the child's rewrite\n")
		gittest.Run(t, repoPath, "push", "-q", "origin", "child")
		childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
		push := storepkg.Push{
			Ticket: derive.TicketURL(f.child.URL), Tip: derive.SHA(childTip), BaseSHA: derive.SHA(f.parentTip0),
			BaseBranch: "parent", At: at,
		}
		if err := store.RecordPush(t.Context(), push); err != nil {
			t.Fatalf("RecordPush(%q): %v", f.child.URL, err)
		}

		squashParentIntoMain(t, root, repoPath)
		advanceMain(t, root, "parent.txt", "main's own rewrite\n")
		gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
		mainSHA := gittest.Run(t, repoPath, "rev-parse", "origin/main")

		obs := mergedObservation(f, "parent")
		obs.PRs[branchRef("repo", "parent")] = derive.PR{
			Number: 1, HeadRef: "parent", BaseRef: "main", State: derive.Merged, HeadOid: derive.SHA(f.parentTip0),
		}
		obs.BranchTips[branchRef("repo", derive.DefaultBaseBranch)] = derive.SHA(mainSHA)
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refresh_conflicted", "") {
			t.Fatalf("events = %+v, want refresh_conflicted: the child's parent.txt conflicts with main's", events)
		}
		restacked, err := store.RestackedSinceLastPush(t.Context())
		if err != nil {
			t.Fatalf("RestackedSinceLastPush(): %v", err)
		}
		if !restacked[derive.TicketURL(f.child.URL)] {
			t.Fatalf("RestackedSinceLastPush = %v, want the child: the app's own rebase --onto rewrote "+
				"this branch, and a conflict interrupts that rather than handing it to anyone else", restacked)
		}

		conflicted := filepath.Join(f.childWorktree, "parent.txt")
		if err := os.WriteFile(conflicted, []byte("both rewrites, reconciled\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", conflicted, err)
		}
		gittest.Run(t, f.childWorktree, "add", "parent.txt")
		gittest.Run(t, f.childWorktree, "-c", "core.editor=true", "rebase", "--continue")

		runOnce(t, lp)
		local := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")
		remote := gittest.Run(t, repoPath, "rev-parse", "origin/child")
		if remote != local {
			t.Errorf("origin/child = %q, want the resolved tip %q (it was %q before the restack): the "+
				"work never reaches the pull request without the lease", remote, local, childTip)
		}
	})

	t.Run("a retarget whose refresh declines leaves the row stale", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		gittest.Commit(t, f.childWorktree, "parent.txt", "the child's rewrite\n")
		gittest.Run(t, repoPath, "push", "-q", "origin", "child")
		childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
		push := storepkg.Push{
			Ticket: derive.TicketURL(f.child.URL), Tip: derive.SHA(childTip), BaseSHA: derive.SHA(f.parentTip0),
			BaseBranch: "parent", At: at,
		}
		if err := store.RecordPush(t.Context(), push); err != nil {
			t.Fatalf("RecordPush(%q): %v", f.child.URL, err)
		}

		squashParentIntoMain(t, root, repoPath)
		advanceMain(t, root, "parent.txt", "main's own rewrite\n")
		gittest.Run(t, repoPath, "fetch", "-q", "--prune", "origin")
		mainSHA := gittest.Run(t, repoPath, "rev-parse", "origin/main")

		if out, err := runGitAllowingFailure(
			t, f.childWorktree, "rebase", "--onto", "origin/main", f.parentTip0,
		); err == nil {
			t.Fatalf("the setup rebase succeeded, want it stopped on a conflict: %s", out)
		}

		obs := mergedObservation(f, "parent")
		obs.PRs[branchRef("repo", "parent")] = derive.PR{
			Number: 1, HeadRef: "parent", BaseRef: "main", State: derive.Merged, HeadOid: derive.SHA(f.parentTip0),
		}
		obs.BranchTips[branchRef("repo", derive.DefaultBaseBranch)] = derive.SHA(mainSHA)
		obs.MidMerge[branchRef("repo", "child")] = true
		observe := func(context.Context) (derive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge))
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "retargeted", "at main") {
			t.Fatalf("events = %+v, want a retargeted event: the control this test rests on", events)
		}

		gittest.Run(t, f.childWorktree, "rebase", "--abort")
		obs.MidMerge[branchRef("repo", "child")] = false

		runOnce(t, lp)
		if isAncestor(t, f.childWorktree, f.parentTip0, "HEAD") {
			t.Errorf("the child still carries the parent's own commit %s, so the retarget's stamp is "+
				"still telling baseMoved this row sits on main when it has never been advanced there",
				f.parentTip0)
		}
	})

	t.Run("skips a ticket awaiting input until it leaves that state", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		forge := forgeWithChildPR()
		store := openStore(t)
		f := newStackedFixture(t, repoPath, store, testAt)
		dispositionAs(t, store, f.child.URL, derive.OutcomeAsked, testAt.Add(time.Second))
		mergeParentIntoMain(t, repoPath)
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observing(mergedObservation(f, "parent")), fixedClock(testAt.Add(time.Minute)), cfg, ws,
			runner.ProcessRunner{}, loop.WithForge(forge))

		runOnce(t, lp)
		if got := forge.Calls("Edit"); len(got) != 0 {
			t.Errorf("Edit calls while awaiting input = %+v, want none", got)
		}
		dispositionAs(t, store, f.child.URL, derive.OutcomePush, testAt.Add(2*time.Second))
		runOnce(t, lp)

		want := []ghtest.Call{{Method: "Edit", Repo: repoPath, Branch: "child", Base: "main"}}
		if diff := cmp.Diff(want, forge.Calls("Edit")); diff != "" {
			t.Errorf("Edit calls once answered mismatch (-want +got):\n%s", diff)
		}
	})
}
