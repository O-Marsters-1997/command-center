package loop_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	rderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

func forcePushDivergentCommit(t *testing.T, root, branch string) {
	t.Helper()
	remote := filepath.Join(root, "remote.git")
	clone := filepath.Join(t.TempDir(), "divergent-clone")
	gittest.Run(t, ".", "clone", "-q", remote, clone)
	gittest.Run(t, clone, "config", "user.name", "t")
	gittest.Run(t, clone, "config", "user.email", "t@example.com")
	gittest.Run(t, clone, "checkout", "-q", "-b", branch, "origin/main")
	if err := os.WriteFile(filepath.Join(clone, "divergent.txt"), []byte("someone else's history\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(divergent.txt): %v", err)
	}
	gittest.Run(t, clone, "add", "divergent.txt")
	gittest.Run(t, clone, "commit", "-q", "-m", "diverging commit")
	gittest.Run(t, clone, "push", "-q", "--force", "origin", "HEAD:"+branch)
}

type stackedFixture struct {
	parent, child                 storepkg.Ticket
	parentWorktree, childWorktree string
	parentTip0, mainSHA           string
}

func newStackedFixture(t *testing.T, repoPath string, store *storepkg.Store, at time.Time) stackedFixture {
	t.Helper()
	ctx := t.Context()

	parentWorktree := cutWorktree(t, repoPath, "parent")
	gittest.Commit(t, parentWorktree, "parent.txt", "parent's original work\n")
	gittest.Run(t, repoPath, "push", "-q", "origin", "parent")
	parentTip0 := gittest.Run(t, repoPath, "rev-parse", "refs/heads/parent")

	childWorktree := filepath.Join(t.TempDir(), "wt-child")
	gittest.Run(t, repoPath, "worktree", "add", "-b", "child", childWorktree, "origin/parent")
	gittest.Commit(t, childWorktree, "child.txt", "child's own work\n")
	gittest.Run(t, repoPath, "push", "-q", "origin", "child")
	childTip0 := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")

	parent := storepkg.Ticket{URL: "sandbox://PARENT", Repo: "repo", Branch: "parent", Title: "Rewrite the frontdoor"}
	child := storepkg.Ticket{
		URL: "sandbox://CHILD", Repo: "repo", Branch: "child", BlockedBy: []string{"sandbox://PARENT"},
		Title: "Add the lobby",
	}
	if err := store.UpsertTickets(ctx, []storepkg.Ticket{parent, child}); err != nil {
		t.Fatalf("UpsertTickets(parent, child): %v", err)
	}
	dispositionAsPushed(t, store, parent.URL, at)
	dispositionAsPushed(t, store, child.URL, at)
	mainSHA := gittest.Run(t, repoPath, "rev-parse", "origin/main")
	parentPush := storepkg.Push{
		Ticket: rderive.TicketURL(parent.URL), Tip: rderive.SHA(parentTip0), BaseSHA: rderive.SHA(mainSHA),
		BaseBranch: "main", At: at,
	}
	if err := store.RecordPush(ctx, parentPush); err != nil {
		t.Fatalf("RecordPush(parent): %v", err)
	}
	childPush := storepkg.Push{
		Ticket: rderive.TicketURL(child.URL), Tip: rderive.SHA(childTip0), BaseSHA: rderive.SHA(parentTip0),
		BaseBranch: "parent", At: at,
	}
	if err := store.RecordPush(ctx, childPush); err != nil {
		t.Fatalf("RecordPush(child): %v", err)
	}

	return stackedFixture{
		parent: parent, child: child,
		parentWorktree: parentWorktree, childWorktree: childWorktree, parentTip0: parentTip0, mainSHA: mainSHA,
	}
}

func advanceParent(t *testing.T, repoPath string, f stackedFixture) string {
	t.Helper()
	gittest.Commit(t, f.parentWorktree, "parent-fix.txt", "the fix\n")
	gittest.Run(t, repoPath, "push", "-q", "origin", "parent")
	return gittest.Run(t, repoPath, "rev-parse", "refs/heads/parent")
}

func baseObservation(f stackedFixture, parentTip string) rderive.Observation {
	return rderive.Observation{
		Worktrees: map[rderive.BranchRef]string{
			branchRef("repo", "parent"): f.parentWorktree, branchRef("repo", "child"): f.childWorktree,
		},
		PRs: map[rderive.BranchRef]rderive.PR{
			branchRef("repo", "parent"): {Number: 1, HeadRef: "parent", State: rderive.Open},
			branchRef("repo", "child"):  {Number: 2, HeadRef: "child", State: rderive.Open},
		},
		BranchTips: map[rderive.BranchRef]rderive.SHA{
			branchRef("repo", "parent"):                  rderive.SHA(parentTip),
			branchRef("repo", rderive.DefaultBaseBranch): rderive.SHA(f.mainSHA),
		},
		Runs:     map[rderive.TicketURL]rderive.RunObservation{},
		MidMerge: map[rderive.BranchRef]bool{},
		Settings: map[string]rderive.RepoSettings{"repo": {Stacking: true}},
	}
}

func advanceParentPastTheConflict(t *testing.T, repoPath string, f stackedFixture) string {
	t.Helper()
	gittest.Run(t, f.parentWorktree, "reset", "-q", "--hard", f.parentTip0)
	gittest.Commit(t, f.parentWorktree, "parent-fix2.txt", "a later fix that carries none of the clash\n")
	gittest.Run(t, repoPath, "push", "-q", "--force", "origin", "parent")
	return gittest.Run(t, f.parentWorktree, "rev-parse", "refs/heads/parent")
}

func dispositionAs(t *testing.T, store *storepkg.Store, ticketURL string, outcome rderive.Outcome, at time.Time) {
	t.Helper()
	runID, _, err := store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
		Ticket: ticketURL, Kind: "agent", PromptHash: "hash-1", Workflow: defaultRef,
	})
	if err != nil {
		t.Fatalf("InsertRunSkeleton(%q): %v", ticketURL, err)
	}
	spawn := storepkg.Spawn{RunID: rderive.RunID(runID), Pgid: 111, StartedAt: at, LogPath: "/state/runs/1.jsonl"}
	if err := store.RecordSpawn(t.Context(), spawn); err != nil {
		t.Fatalf("RecordSpawn(%d): %v", runID, err)
	}
	if err := store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: rderive.RunID(runID), Outcome: outcome, ExitCode: option.Some(0),
		Cost: option.None[float64](), EndedAt: at,
	}); err != nil {
		t.Fatalf("RecordDisposition(%d): %v", runID, err)
	}
}

func TestRefresh(t *testing.T) {
	t.Parallel()

	t.Run("merges the advanced parent and the push step delivers it the same tick", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)

		obs := baseObservation(f, parentTip1)
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)

		childHead := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")
		parents := strings.Fields(gittest.Run(t, f.childWorktree, "log", "-1", "--format=%P", childHead))
		if len(parents) != 2 {
			t.Fatalf("child HEAD has %d parents, want 2 (a merge commit): %v", len(parents), parents)
		}
		if _, err := os.Stat(filepath.Join(f.childWorktree, "parent-fix.txt")); err != nil {
			t.Errorf("child worktree does not contain the parent's fix after refresh: %v", err)
		}

		remoteChildTip := gittest.Run(t, filepath.Join(root, "remote.git"), "rev-parse", "refs/heads/child")
		if remoteChildTip != childHead {
			t.Errorf("remote child tip = %s, want %s: the merge commit must be pushed the same tick", remoteChildTip, childHead)
		}

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refreshed", "") {
			t.Errorf("events = %+v, want a refreshed event", events)
		}
		if !hasEvent(events, "pushed", childHead) {
			t.Errorf("events = %+v, want a pushed event naming the merge commit %s", events, childHead)
		}

		pushes := planInput(t, store).Verdict.PushRows
		if got := pushes[rderive.TicketURL(f.child.URL)].BaseSHAAtPush; string(got) != parentTip1 {
			t.Errorf("child's recorded base sha = %s, want the advanced parent tip %s", got, parentTip1)
		}
	})

	t.Run("a git failure records a tick error naming the step and branch", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)
		childTip := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")
		unresolvable := strings.Repeat("0", 39) + "1"
		pushedAt := at.Add(time.Second)
		push := storepkg.Push{
			Ticket: rderive.TicketURL(f.child.URL), Tip: rderive.SHA(childTip), BaseSHA: rderive.SHA(unresolvable),
			BaseBranch: "parent", At: pushedAt,
		}
		if err := store.RecordPush(t.Context(), push); err != nil {
			t.Fatalf("RecordPush(%q): %v", f.child.URL, err)
		}

		obs := baseObservation(f, parentTip1)
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})

		if err := lp.RunOnce(t.Context()); err == nil {
			t.Fatal("RunOnce = nil, want the refresh failure")
		}

		tickErr, err := store.LastError(t.Context())
		if err != nil || tickErr.IsNone() {
			t.Fatalf("LastError: last=%v err=%v", tickErr, err)
		}
		if want := "refresh: repo/child: "; !strings.HasPrefix(tickErr.Unwrap().Message, want) {
			t.Errorf("tick error = %q, want prefix %q", tickErr.Unwrap().Message, want)
		}
	})

	t.Run("merges an advanced main into a root row", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		advanceMain(t, root, "main-fix.txt", "someone else's landed work\n")
		gittest.Run(t, repoPath, "fetch", "-q", "origin", "main")
		mainTip1 := gittest.Run(t, repoPath, "rev-parse", "refs/remotes/origin/main")

		obs := baseObservation(f, f.parentTip0)
		obs.BranchTips[branchRef("repo", rderive.DefaultBaseBranch)] = rderive.SHA(mainTip1)
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)

		if _, err := os.Stat(filepath.Join(f.parentWorktree, "main-fix.txt")); err != nil {
			t.Errorf("parent worktree does not contain main's own advance after refresh: %v", err)
		}

		pushes := planInput(t, store).Verdict.PushRows
		if got := pushes[rderive.TicketURL(f.parent.URL)].BaseSHAAtPush; string(got) != mainTip1 {
			t.Errorf("parent's recorded base sha = %s, want the advanced main tip %s", got, mainTip1)
		}
	})

	t.Run("never touches a worktree with a live run", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)
		childTip0 := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")

		obs := baseObservation(f, parentTip1)
		obs.Runs[rderive.TicketURL(f.child.URL)] = rderive.RunObservation{Alive: true}
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)

		if got := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD"); got != childTip0 {
			t.Errorf("child worktree HEAD = %s, want unchanged %s: a live run must never see a git write (inv. 4)",
				got, childTip0)
		}
		events := reconciletest.Events(t, store, "")
		if hasEvent(events, "refreshed", "") || hasEvent(events, "refresh_refused", "") {
			t.Errorf("events = %+v, want no refresh activity while a run is alive", events)
		}
	})

	t.Run("the verb records why it did nothing while a run is alive", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)

		obs := baseObservation(f, parentTip1)
		obs.Runs[rderive.TicketURL(f.child.URL)] = rderive.RunObservation{Alive: true}
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		reconciletest.Verb(t, store, storepkg.VerbRequest{
			Ticket: f.child.URL, Verb: rderive.VerbRefresh, At: at.Add(time.Second),
		})

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refresh_refused", "a run is alive") {
			t.Errorf("events = %+v, want a refresh_refused naming the live run as why the manual refresh did nothing", events)
		}
	})

	t.Run("a held refresh verb does nothing until its hold passes", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)

		obs := baseObservation(f, parentTip1)
		obs.Runs[rderive.TicketURL(f.child.URL)] = rderive.RunObservation{Alive: true}
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		reconciletest.Verb(t, store, storepkg.VerbRequest{
			Ticket: f.child.URL, Verb: rderive.VerbRefresh, At: at, HoldUntil: at.Add(time.Hour),
		})

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if hasEvent(events, "refresh_refused", "a run is alive") {
			t.Errorf("events = %+v, want the held refresh not yet acted on", events)
		}
		pending, err := store.PendingIntents(t.Context(), rderive.VerbRefresh)
		if err != nil || len(pending) != 1 {
			t.Errorf("PendingVerbIntents(refresh) = %+v, %v, want the held intent still pending", pending, err)
		}
	})

	t.Run("a refused fast-forward is not retried automatically, but the verb retries it", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)

		forcePushDivergentCommit(t, root, "child")
		gittest.Run(t, repoPath, "fetch", "-q", "origin")
		childTip0 := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")

		obs := baseObservation(f, parentTip1)
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)

		if got := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD"); got != childTip0 {
			t.Errorf("child worktree HEAD = %s, want unchanged %s: a refused fast-forward must not touch it", got, childTip0)
		}

		facts, err := store.RefreshFacts(t.Context())
		if err != nil {
			t.Fatalf("RefreshFacts(): %v", err)
		}
		if !facts[rderive.TicketURL(f.child.URL)].Refused {
			t.Fatalf("refresh facts = %+v, want %s refused", facts, f.child.URL)
		}

		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refresh_refused", "") {
			t.Errorf("events = %+v, want a refresh_refused event", events)
		}

		if err := lp.RunOnce(t.Context()); err != nil {
			t.Fatalf("second RunOnce: %v", err)
		}
		if refusalCount := len(reconciletest.Events(t, store, "refresh_refused")); refusalCount != 1 {
			t.Errorf("refresh_refused events = %d after a second automatic tick, want still 1: no auto-retry", refusalCount)
		}

		gittest.Run(t, f.childWorktree, "push", "-q", "--force", "origin", "child")
		reconciletest.Verb(t, store,
			storepkg.VerbRequest{Ticket: f.child.URL, Verb: rderive.VerbRefresh, At: at.Add(time.Hour)})
		if err := lp.RunOnce(t.Context()); err != nil {
			t.Fatalf("retry RunOnce: %v", err)
		}

		newHead := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")
		if newHead == childTip0 {
			t.Error("the refresh verb must retry the fast-forward and merge, but the worktree is unchanged")
		}
		pending, err := store.PendingIntents(t.Context(), rderive.VerbRefresh)
		if err != nil {
			t.Fatalf("PendingVerbIntents(refresh): %v", err)
		}
		if len(pending) != 0 {
			t.Errorf("pending refresh intents = %+v, want none: consumed", pending)
		}
	})

	t.Run("a conflicted refresh writes one event and a row per unmerged path", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		dsn := cctest.DSN(t)
		store, err := storepkg.OpenStore(dsn, storepkg.MaxOpenConns(2), storepkg.SkipMigrate())
		if err != nil {
			t.Fatalf("OpenStore: %v", err)
		}
		t.Cleanup(func() {
			if err := store.Close(); err != nil {
				t.Errorf("close store: %v", err)
			}
		})
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := conflictingAdvance(t, repoPath, store, f, at)

		obs := baseObservation(f, parentTip1)
		obs.BranchTips[branchRef("repo", "child")] = rderive.SHA(gittest.Run(t, repoPath, "rev-parse", "refs/heads/child"))
		observe := func(ctx context.Context) (rderive.Observation, error) {
			mid, err := git.MidMerge(ctx, f.childWorktree)
			if err != nil {
				return rderive.Observation{}, err
			}
			obs.MidMerge[branchRef("repo", "child")] = mid
			return obs, nil
		}

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		pool, err := pgxpool.New(t.Context(), dsn)
		if err != nil {
			t.Fatalf("pgxpool.New: %v", err)
		}
		t.Cleanup(pool.Close)
		lp := newLoopWithDeps(store, loop.Deps{
			Repos: repos.New(pool, nil, nil, nil, nil), Observe: lift(observe),
			Reconcile: reconcile.New(store, usage.New(pool, nil), cfg, nil),
			Clock:     fixedClock(at.Add(time.Minute)), Config: cfg, Workspace: ws, Runner: runner.ProcessRunner{},
		})
		runOnce(t, lp)

		if got := len(reconciletest.Events(t, store, storepkg.EventRefreshConflicted)); got != 1 {
			t.Errorf("refresh_conflicted events = %d, want 1", got)
		}
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Fatalf("sql.Open(pgx): %v", err)
		}
		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Errorf("close raw database: %v", err)
			}
		})
		rows, err := db.QueryContext(t.Context(), `SELECT path, generated FROM conflict_paths ORDER BY path`)
		if err != nil {
			t.Fatalf("select conflict_paths: %v", err)
		}
		t.Cleanup(func() {
			if err := rows.Close(); err != nil {
				t.Errorf("close conflict_paths rows: %v", err)
			}
		})
		var got []derive.ConflictPath
		for rows.Next() {
			var p derive.ConflictPath
			if err := rows.Scan(&p.Path, &p.Generated); err != nil {
				t.Fatalf("scan conflict_paths: %v", err)
			}
			got = append(got, p)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read conflict_paths: %v", err)
		}
		want := []derive.ConflictPath{{Path: "shared.txt"}}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("conflict_paths mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("auto refresh retries once the branch is resolved and pushed outside the app", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := conflictingAdvance(t, repoPath, store, f, at)

		obs := baseObservation(f, parentTip1)
		obs.BranchTips[branchRef("repo", "child")] = rderive.SHA(gittest.Run(t, repoPath, "rev-parse", "refs/heads/child"))
		observe := func(ctx context.Context) (rderive.Observation, error) {
			mid, err := git.MidMerge(ctx, f.childWorktree)
			if err != nil {
				return rderive.Observation{}, err
			}
			obs.MidMerge[branchRef("repo", "child")] = mid
			return obs, nil
		}

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)
		runOnce(t, lp)
		events := reconciletest.Events(t, store, "")
		if !hasEvent(events, "refresh_conflicted", "") {
			t.Fatalf("events = %+v, want a refresh_conflicted event", events)
		}

		clone := filepath.Join(t.TempDir(), "outside-clone")
		gittest.Run(t, ".", "clone", "-q", filepath.Join(root, "remote.git"), clone)
		gittest.Run(t, clone, "config", "user.name", "t")
		gittest.Run(t, clone, "config", "user.email", "t@example.com")
		gittest.Run(t, clone, "checkout", "-q", "child")
		gittest.Run(t, clone, "merge", "-q", "-X", "ours", "-m", "resolved by hand", "origin/parent")
		gittest.Run(t, clone, "push", "-q", "origin", "child")
		gittest.Run(t, repoPath, "fetch", "-q", "origin", "child")
		cloneHead := gittest.Run(t, clone, "rev-parse", "HEAD")
		obs.BranchTips[branchRef("repo", "child")] = rderive.SHA(cloneHead)

		reconciletest.Verb(t, store,
			storepkg.VerbRequest{Ticket: f.child.URL, Verb: rderive.VerbAbort, At: at.Add(time.Hour)})
		runOnce(t, lp)

		eventsAfter := reconciletest.Events(t, store, "")
		if !hasEvent(eventsAfter, "refreshed", "") {
			t.Errorf("events = %+v, want a refreshed event once the branch was resolved and pushed "+
				"outside the app, with no refresh verb", eventsAfter)
		}
	})

	t.Run("auto refresh retries once the base moves past the failed merge", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := conflictingAdvance(t, repoPath, store, f, at)
		childTip0 := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")

		obs := baseObservation(f, parentTip1)
		obs.BranchTips[branchRef("repo", "child")] = rderive.SHA(childTip0)
		observe := func(ctx context.Context) (rderive.Observation, error) {
			mid, err := git.MidMerge(ctx, f.childWorktree)
			if err != nil {
				return rderive.Observation{}, err
			}
			obs.MidMerge[branchRef("repo", "child")] = mid
			return obs, nil
		}

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)
		runOnce(t, lp)

		reconciletest.Verb(t, store,
			storepkg.VerbRequest{Ticket: f.child.URL, Verb: rderive.VerbAbort, At: at.Add(time.Hour)})
		runOnce(t, lp)

		events := reconciletest.Events(t, store, "")
		if hasEvent(events, "refreshed", "") {
			t.Fatalf("events = %+v, want no refreshed event yet: the base has not moved past the failed merge", events)
		}

		parentTip2 := advanceParentPastTheConflict(t, repoPath, f)
		obs.BranchTips[branchRef("repo", "parent")] = rderive.SHA(parentTip2)

		if err := lp.RunOnce(t.Context()); err != nil {
			t.Fatalf("retry RunOnce: %v", err)
		}

		eventsAfter := reconciletest.Events(t, store, "")
		if !hasEvent(eventsAfter, "refreshed", "") {
			t.Errorf("events = %+v, want a refreshed event once the base moved past the failed merge, "+
				"with no refresh verb", eventsAfter)
		}
		if _, err := os.Stat(filepath.Join(f.childWorktree, "parent-fix2.txt")); err != nil {
			t.Errorf("child worktree does not contain the base's later fix after auto-refresh: %v", err)
		}
	})

	t.Run("auto refresh does not retry an unchanged conflict", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := conflictingAdvance(t, repoPath, store, f, at)
		childTip0 := gittest.Run(t, repoPath, "rev-parse", "refs/heads/child")

		obs := baseObservation(f, parentTip1)
		obs.BranchTips[branchRef("repo", "child")] = rderive.SHA(childTip0)
		observe := func(ctx context.Context) (rderive.Observation, error) {
			mid, err := git.MidMerge(ctx, f.childWorktree)
			if err != nil {
				return rderive.Observation{}, err
			}
			obs.MidMerge[branchRef("repo", "child")] = mid
			return obs, nil
		}

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})
		runOnce(t, lp)
		runOnce(t, lp)

		reconciletest.Verb(t, store,
			storepkg.VerbRequest{Ticket: f.child.URL, Verb: rderive.VerbAbort, At: at.Add(time.Hour)})
		runOnce(t, lp)
		runOnce(t, lp)

		if conflicts := len(reconciletest.Events(t, store, "refresh_conflicted")); conflicts != 1 {
			t.Errorf("refresh_conflicted events = %d, want still 1: nothing has moved, so autoRefresh "+
				"must not retry the same merge", conflicts)
		}
	})

	t.Run("the verb records why it declined", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		at := testAt

		f := newStackedFixture(t, repoPath, store, at)
		parentTip1 := advanceParent(t, repoPath, f)

		obs := baseObservation(f, parentTip1)
		delete(obs.PRs, branchRef("repo", "parent"))
		observe := func(context.Context) (rderive.Observation, error) { return obs, nil }

		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observe, fixedClock(at.Add(time.Minute)), cfg, ws, runner.ProcessRunner{})

		runOnce(t, lp)
		events := reconciletest.Events(t, store, "")
		if hasEvent(events, "refresh_refused", "") {
			t.Errorf("events = %+v, want no refresh_refused from an automatic tick", events)
		}

		reconciletest.Verb(t, store,
			storepkg.VerbRequest{Ticket: f.child.URL, Verb: rderive.VerbRefresh, At: at.Add(time.Hour)})
		runOnce(t, lp)

		events = reconciletest.Events(t, store, "")
		if !hasEvent(events, "refresh_refused", f.parent.URL) {
			t.Errorf("events = %+v, want a refresh_refused naming the blocker %s", events, f.parent.URL)
		}

		pending, err := store.PendingIntents(t.Context(), rderive.VerbRefresh)
		if err != nil {
			t.Fatalf("PendingVerbIntents(refresh): %v", err)
		}
		if len(pending) != 0 {
			t.Errorf("pending refresh intents = %+v, want none: consumed", pending)
		}
	})

	t.Run("leaves an awaiting-input worktree untouched until it leaves that state", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		store := openStore(t)
		f := newStackedFixture(t, repoPath, store, testAt)
		dispositionAs(t, store, f.child.URL, rderive.OutcomeAsked, testAt.Add(time.Second))
		parentTip1 := advanceParent(t, repoPath, f)
		childTip0 := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD")
		cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
		lp := newLoop(store, observing(baseObservation(f, parentTip1)), fixedClock(testAt.Add(time.Minute)), cfg, ws,
			runner.ProcessRunner{})

		runOnce(t, lp)
		if got := gittest.Run(t, f.childWorktree, "rev-parse", "HEAD"); got != childTip0 {
			t.Errorf("child HEAD while awaiting input = %s, want %s", got, childTip0)
		}
		events := reconciletest.Events(t, store, "")
		if hasEvent(events, "refreshed", "") || hasEvent(events, "refresh_refused", "") {
			t.Error("Events() has refresh activity while awaiting input, want none")
		}
		dispositionAs(t, store, f.child.URL, rderive.OutcomePush, testAt.Add(2*time.Second))
		runOnce(t, lp)
		if !hasEvent(reconciletest.Events(t, store, ""), "refreshed", "") {
			t.Error("Events() has no refreshed once the ticket left awaiting input")
		}
	})

	t.Run("a conflicting refresh leaves the worktree mid-merge and the row refresh_conflicted", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		c := newConflictFixture(t, root, repoPath, testAt)

		c.tick(t)
		if !c.midMerge(t) {
			t.Fatal("child worktree has no MERGE_HEAD, want it left mid-merge")
		}
		c.tick(t)

		if row := rowFor(t, c.server, c.f.child.URL); row.State != "Refresh conflicted" {
			t.Errorf("child state = %q, want Refresh conflicted", row.State)
		}
	})

	t.Run("a hand resolution clears the conflict with no verb and is pushed", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		c := newConflictFixture(t, root, repoPath, testAt)
		parentTip1 := gittest.Run(t, repoPath, "rev-parse", "refs/heads/parent")
		c.tick(t)
		c.tick(t)

		gittest.Commit(t, c.f.childWorktree, "shared.txt", "both lines, reconciled\n")
		if c.midMerge(t) {
			t.Fatal("committing the resolution left MERGE_HEAD behind")
		}
		c.tick(t)

		if row := rowFor(t, c.server, c.f.child.URL); row.State == "Refresh conflicted" {
			t.Errorf("child state after hand resolution = %q, want it cleared", row.State)
		}
		pushes := planInput(t, c.store).Verdict.PushRows
		if got := pushes[rderive.TicketURL(c.f.child.URL)].BaseSHAAtPush; string(got) != parentTip1 {
			t.Errorf("child's recorded base sha = %s, want the advanced parent tip %s", got, parentTip1)
		}
	})

	t.Run("a git failure that is not a conflict is a tick error", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		c := newConflictFixture(t, root, repoPath, testAt)
		gittest.Run(t, repoPath, "update-ref", "-d", "refs/remotes/origin/parent")

		if err := c.loop.RunOnce(t.Context()); err == nil {
			t.Error("RunOnce() error = nil, want the failed advance reported")
		}
		if hasEvent(reconciletest.Events(t, c.store, ""), "refresh_conflicted", "") {
			t.Error("Events() has refresh_conflicted, want none: the worktree is not mid-merge")
		}
	})

	t.Run("a requested refresh of a mid-merge worktree keeps the recorded conflict for resolve", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		fake := &runnertest.Runner{}
		c := newConflictFixtureWith(t, root, repoPath, testAt, fake, nil)
		c.tick(t)
		c.tick(t)

		reconciletest.Verb(t, c.store, storepkg.VerbRequest{
			Ticket: c.f.child.URL, Verb: rderive.VerbRefresh, At: testAt.Add(time.Hour),
		})
		c.tick(t)
		c.tick(t)

		if hasEvent(reconciletest.Events(t, c.store, ""), storepkg.EventRefreshRefused, "") {
			t.Error("Events() has refresh_refused, want none: it would hide the recorded conflict")
		}
		spawns := fake.Spawns()
		if len(spawns) != 1 {
			t.Fatalf("spawns across the conflict ticks = %d, want 1: one run per tip pair", len(spawns))
		}
		if !strings.Contains(spawns[0].Prompt, "shared.txt") {
			t.Errorf("conflict run prompt = %q, want it to name the conflicted path", spawns[0].Prompt)
		}
	})
}
