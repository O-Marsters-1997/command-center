package loop_test

import (
	"context"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	rderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestLoop_conflict(t *testing.T) {
	t.Parallel()
	root, repoPath := repoWithOrigin(t)
	store := openStore(t)
	at := testAt

	f := newStackedFixture(t, repoPath, store, at)
	parentTip := conflictingAdvance(t, repoPath, store, f, at)
	obs := baseObservation(f, parentTip)
	obs.BranchTips[branchRef("repo", "child")] = rderive.SHA(gittest.Run(t, repoPath, "rev-parse", "refs/heads/child"))
	observe := func(ctx context.Context) (rderive.Observation, error) {
		mid, err := git.MidMerge(ctx, f.childWorktree)
		if err != nil {
			return rderive.Observation{}, err
		}
		obs.MidMerge[branchRef("repo", "child")] = mid
		return obs, nil
	}

	cfg, ws := testConfigAndWorkspace(t, root, 1, nil)
	fake := &runnertest.Runner{}
	lp := newLoop(store, observe, fixedClock(at.Add(1)), cfg, ws, fake)

	for range 3 {
		runOnce(t, lp)
	}
	if got := len(fake.Spawns()); got != 1 {
		t.Fatalf("spawns after the conflicted refresh = %d, want 1", got)
	}

	got := fake.Spawns()[0].Prompt
	if !strings.Contains(got, "## Merge conflict") || !strings.Contains(got, "shared.txt") {
		t.Errorf("conflict run prompt = %q, want the merge conflict section naming shared.txt", got)
	}

	for range 5 {
		runOnce(t, lp)
	}
	if got := len(fake.Spawns()); got != 1 {
		t.Errorf("spawns across repeated ticks at one tip pair = %d, want 1", got)
	}
}
