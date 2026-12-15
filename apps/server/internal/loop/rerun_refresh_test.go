package loop_test

import (
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func queueReRunOfFailedRun(t *testing.T, f *pushFixture) {
	t.Helper()
	runID, _, err := f.Store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
		Ticket: f.Ticket.URL, Kind: "agent", PromptHash: "hash-1", Workflow: defaultRef,
	})
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	spawn := storepkg.Spawn{RunID: derive.RunID(runID), Pgid: 111, StartedAt: testAt, LogPath: "/state/runs/1.jsonl"}
	if err := f.Store.RecordSpawn(t.Context(), spawn); err != nil {
		t.Fatalf("RecordSpawn: %v", err)
	}
	if err := f.Store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(runID), Outcome: derive.OutcomeFailed, ExitCode: option.Some(1),
		Cost: option.None[float64](), EndedAt: testAt,
	}); err != nil {
		t.Fatalf("RecordDisposition: %v", err)
	}
	reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
		Ticket: f.Ticket.URL, Verb: "re-run", At: testAt.Add(time.Second),
	})
}

func advanceOriginMain(t *testing.T, f *pushFixture, file, body string) string {
	t.Helper()
	sha := gittest.Commit(t, f.Repo, file, body)
	gittest.Run(t, f.Repo, "push", "-q", "origin", "main")
	return sha
}

func TestReRun_RefreshesWorktree(t *testing.T) {
	t.Parallel()

	t.Run("a clean worktree with no commits is fast-forwarded to the base tip", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		queueReRunOfFailedRun(t, f)
		tip := advanceOriginMain(t, f, "base.txt", "new base work")
		fake := &runnertest.Runner{}
		f.reset(testAt.Add(time.Second), fake)
		f.tick(t)

		if got := len(fake.Spawns()); got != 1 {
			t.Fatalf("spawns = %d, want 1", got)
		}
		if got := f.head(t, f.Worktree, "HEAD"); got != tip {
			t.Errorf("worktree HEAD = %s, want the base tip %s", got, tip)
		}
	})

	t.Run("a worktree with unpushed commits is rebased onto the base tip", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		queueReRunOfFailedRun(t, f)
		gittest.Commit(t, f.Worktree, "mine.txt", "agent work")
		tip := advanceOriginMain(t, f, "base.txt", "new base work")
		fake := &runnertest.Runner{}
		f.reset(testAt.Add(time.Second), fake)
		f.tick(t)

		if got := len(fake.Spawns()); got != 1 {
			t.Fatalf("spawns = %d, want 1", got)
		}
		if got := f.head(t, f.Worktree, "HEAD~1"); got != tip {
			t.Errorf("worktree HEAD~1 = %s, want the base tip %s", got, tip)
		}
	})

	t.Run("a conflict is aborted once, recorded and nothing is spawned", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		queueReRunOfFailedRun(t, f)
		mine := gittest.Commit(t, f.Worktree, "same.txt", "agent version")
		advanceOriginMain(t, f, "same.txt", "base version")
		fake := &runnertest.Runner{}
		f.reset(testAt.Add(time.Second), fake)
		f.tick(t)

		if got := len(fake.Spawns()); got != 0 {
			t.Errorf("spawns = %d, want 0", got)
		}
		if got := f.head(t, f.Worktree, "HEAD"); got != mine {
			t.Errorf("worktree HEAD = %s, want the untouched branch tip %s", got, mine)
		}
		if got := gittest.Run(t, f.Worktree, "status", "--porcelain"); got != "" {
			t.Errorf("worktree status = %q, want clean after the abort", got)
		}
		if events := reconciletest.Events(t, f.Store, storepkg.EventRefreshConflicted); len(events) != 1 {
			t.Errorf("refresh_conflicted events = %d, want 1", len(events))
		}
	})
}
