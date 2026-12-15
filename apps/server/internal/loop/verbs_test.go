package loop_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

type removeWorktreeFixture struct {
	root, repoPath, worktreePath string
	store                        *storepkg.Store
	ws                           config.Workspace
	cfg                          config.Config
	ticket                       storepkg.Ticket
	runID                        int64
	at                           time.Time
	forge                        *ghtest.Forge
	forgeOption                  loop.Option
	failRemove                   bool
	postHook                     bool
}

func newRemoveWorktreeFixture(t *testing.T, branch string) removeWorktreeFixture {
	t.Helper()
	root, repoPath := repoWithOrigin(t)
	forge := &ghtest.Forge{}
	worktreePath := cutWorktree(t, repoPath, branch)
	gittest.Commit(t, worktreePath, "agent.txt", "agent was here\n")
	gittest.Run(t, worktreePath, "push", "-q", "-u", "origin", branch)

	store := openStore(t)
	ticket := storepkg.Ticket{URL: "sandbox://" + strings.ToUpper(branch), Repo: "repo", Branch: branch}
	if err := store.UpsertTickets(t.Context(), []storepkg.Ticket{ticket}); err != nil {
		t.Fatalf("UpsertTickets(%q): %v", ticket.URL, err)
	}

	at := testAt
	runID, _, err := store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
		Ticket: ticket.URL, Kind: "agent", PromptHash: "hash-1", Workflow: defaultRef,
	})
	if err != nil {
		t.Fatalf("InsertRunSkeleton(%q): %v", ticket.URL, err)
	}
	logPath := filepath.Join("runs", fmt.Sprintf("%d.jsonl", runID))
	spawn := storepkg.Spawn{RunID: derive.RunID(runID), Pgid: 111, StartedAt: at, LogPath: logPath}
	if err := store.RecordSpawn(t.Context(), spawn); err != nil {
		t.Fatalf("RecordSpawn(%d): %v", runID, err)
	}
	exitCode := 0
	if err := store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(runID), Outcome: derive.OutcomeFailed, ExitCode: option.Some(exitCode),
		Cost: option.None[float64](), EndedAt: at,
	}); err != nil {
		t.Fatalf("RecordDisposition(%d): %v", runID, err)
	}

	cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
	writeRunLogFiles(t, ws.RunsDir, int64(runID))

	return removeWorktreeFixture{
		root: root, repoPath: repoPath, worktreePath: worktreePath,
		store: store, ws: ws, cfg: cfg, ticket: ticket, runID: int64(runID), at: at,
		forge: forge, forgeOption: loop.WithForge(forge),
	}
}

func writeRunLogFiles(t *testing.T, runsDir string, runID int64) {
	t.Helper()
	for _, ext := range []string{"jsonl", "prompt"} {
		path := filepath.Join(runsDir, fmt.Sprintf("%d.%s", runID, ext))
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}
}

func runLogFilesExist(runsDir string, runID int64) bool {
	for _, ext := range []string{"jsonl", "prompt"} {
		if _, err := os.Stat(filepath.Join(runsDir, fmt.Sprintf("%d.%s", runID, ext))); err == nil {
			return true
		}
	}
	return false
}

func (f removeWorktreeFixture) requestRemoveWorktree(t *testing.T, obs derive.Observation) error {
	t.Helper()
	at := f.at.Add(time.Second)
	reconciletest.Verb(t, f.store, storepkg.VerbRequest{Ticket: f.ticket.URL, Verb: "remove-worktree", At: at})
	return f.tick(t, obs, at)
}

func (f removeWorktreeFixture) tick(t *testing.T, obs derive.Observation, at time.Time) error {
	t.Helper()
	observe := func(context.Context) (derive.Observation, error) { return obs, nil }
	worktreeOption := loop.WithWorktrees(git.Library{})
	switch {
	case f.failRemove:
		worktreeOption = loop.WithWorktrees(failingRemove{})
	case f.postHook:
		worktreeOption = loop.WithWorktrees(postHookWorktrees{})
	}
	lp := newLoop(f.store, observe, fixedClock(at), f.cfg, f.ws, runner.ProcessRunner{},
		f.forgeOption, worktreeOption)
	return lp.RunOnce(t.Context())
}

func TestRemoveWorktree(t *testing.T) {
	t.Parallel()

	t.Run("settles a merged row, keeping its logs until retention lapses", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs: map[derive.BranchRef]derive.PR{
				branchRef("repo", "cc-1"): {State: derive.Merged, Number: 7, MergedAt: f.at.Add(time.Minute)},
			},
		}

		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Errorf("worktree still exists at %s", f.worktreePath)
		}
		if gittest.HasRef(t, f.repoPath, "refs/heads/cc-1") {
			t.Error("the local branch still exists after remove-worktree")
		}
		if !runLogFilesExist(f.ws.RunsDir, f.runID) {
			t.Error("run log files were pruned at settle, want them kept")
		}
		settled, err := f.store.SettledTicket(t.Context(), f.ticket.URL)
		if err != nil {
			t.Fatalf("SettledTicket: %v", err)
		}
		if settled.Outcome != storepkg.SettledMerged || settled.Runs != 1 {
			t.Errorf("settlement = %+v, want merged over one run", settled.Settlement)
		}
		later := f.at.Add(storepkg.RunLogRetention + 24*time.Hour)
		if err := f.tick(t, derive.Observation{}, later); err != nil {
			t.Fatalf("RunOnce (after retention): %v", err)
		}
		if runLogFilesExist(f.ws.RunsDir, f.runID) {
			t.Error("run log files survived the retention period")
		}
		events := reconciletest.Events(t, f.store, "")
		if !hasEvent(events, "worktree_removed", "") {
			t.Error("no worktree_removed event")
		}

		if calls := f.forge.Calls("CloseIssue"); len(calls) != 1 || calls[0].Issue != f.ticket.URL {
			t.Errorf("CloseIssue calls = %+v, want one close for %s", calls, f.ticket.URL)
		}

		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 0 {
			t.Errorf("tickets = %+v, want the merged ticket's row dropped from the fleet", tickets)
		}
	})

	t.Run("queues and removes a merged worktree without a verb", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}

		if err := f.tick(t, obs, f.at.Add(time.Second)); err != nil {
			t.Fatalf("RunOnce (queue): %v", err)
		}
		pending, err := f.store.PendingIntentsByTicket(t.Context())
		if err != nil {
			t.Fatalf("PendingIntents(): %v", err)
		}
		if got := pending[derive.TicketURL(f.ticket.URL)]; len(got) != 1 || got[0].Verb != derive.VerbRemoveWorktree {
			t.Fatalf("pending intents = %+v, want one remove-worktree", got)
		}

		if err := f.tick(t, obs, f.at.Add(2*time.Second)); err != nil {
			t.Fatalf("RunOnce (remove): %v", err)
		}
		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Errorf("worktree still exists at %s", f.worktreePath)
		}
		events := reconciletest.Events(t, f.store, "")
		if !hasEvent(events, "worktree_removed", "") {
			t.Error("no worktree_removed event")
		}
		rec := intentOf(t, f.store, derive.VerbRemoveWorktree)
		if rec.QueuedBy != derive.QueuedByLoop || rec.Outcome != derive.IntentDone {
			t.Errorf("auto removal record = queued by %q, outcome %q, want %q and %q",
				rec.QueuedBy, rec.Outcome, derive.QueuedByLoop, derive.IntentDone)
		}
	})

	t.Run("removes once when the verb and the loop both queued it", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}
		at := f.at.Add(time.Second)
		for range 2 {
			reconciletest.Verb(t, f.store, storepkg.VerbRequest{Ticket: f.ticket.URL, Verb: derive.VerbRemoveWorktree, At: at})
		}

		if err := f.tick(t, obs, at); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Errorf("worktree still exists at %s", f.worktreePath)
		}
		events := reconciletest.Events(t, f.store, "")
		if hasEvent(events, storepkg.EventRemoveWorktreeRefused, "") {
			t.Error("the duplicate intent recorded a refusal")
		}
		pending, err := f.store.PendingIntentsByTicket(t.Context())
		if err != nil {
			t.Fatalf("PendingIntents(): %v", err)
		}
		if got := pending[derive.TicketURL(f.ticket.URL)]; len(got) != 0 {
			t.Errorf("pending intents = %+v, want both consumed", got)
		}
	})

	t.Run("leaves a removal held for undo alone", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}
		at := f.at.Add(time.Second)
		reconciletest.Verb(t, f.store, storepkg.VerbRequest{
			Ticket: f.ticket.URL, Verb: derive.VerbRemoveWorktree, At: at, HoldUntil: at.Add(time.Minute),
		})

		if err := f.tick(t, obs, at); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		if _, err := os.Stat(f.worktreePath); err != nil {
			t.Errorf("worktree while the removal is held: %v, want it preserved", err)
		}
		pending, err := f.store.PendingIntentsByTicket(t.Context())
		if err != nil {
			t.Fatalf("PendingIntents(): %v", err)
		}
		if got := pending[derive.TicketURL(f.ticket.URL)]; len(got) != 1 {
			t.Errorf("pending intents = %+v, want only the held one", got)
		}
	})

	t.Run("leaves a refused auto-removal in place and never requeues it", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		f.failRemove = true
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}

		for i := range 3 {
			if err := f.tick(t, obs, f.at.Add(time.Duration(i+1)*time.Second)); err != nil {
				t.Fatalf("RunOnce (tick %d): %v", i+1, err)
			}
		}

		if _, err := os.Stat(f.worktreePath); err != nil {
			t.Errorf("worktree after refused removal: %v, want it preserved", err)
		}
		pending, err := f.store.PendingIntentsByTicket(t.Context())
		if err != nil {
			t.Fatalf("PendingIntents(): %v", err)
		}
		if got := pending[derive.TicketURL(f.ticket.URL)]; len(got) != 0 {
			t.Errorf("pending intents after a refusal = %+v, want none requeued", got)
		}
		if refusals := len(reconciletest.Events(t, f.store, storepkg.EventRemoveWorktreeRefused)); refusals != 1 {
			t.Errorf("remove_worktree_refused events = %d, want 1", refusals)
		}
		rec := intentOf(t, f.store, derive.VerbRemoveWorktree)
		if rec.Outcome != derive.IntentFailed || !strings.Contains(rec.Detail, "forge refused") {
			t.Errorf("refused removal record = outcome %q, detail %q, want failed with the forge error", rec.Outcome, rec.Detail)
		}
	})

	t.Run("a failed post hook still counts as removed", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		f.postHook = true
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}

		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		events := reconciletest.Events(t, f.store, "")
		if !hasEvent(events, "worktree_removed", "") || hasEvent(events, "remove_worktree_refused", "") {
			t.Errorf("events = %+v, want worktree_removed and no refusal", events)
		}
	})

	t.Run("on a merged row repairs dependents' blocked_by", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		dependent := storepkg.Ticket{URL: "sandbox://CC-2", Repo: "repo", Branch: "cc-2", BlockedBy: []string{f.ticket.URL}}
		if err := f.store.UpsertTickets(t.Context(), []storepkg.Ticket{dependent}); err != nil {
			t.Fatalf("UpsertTickets(%q): %v", dependent.URL, err)
		}

		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}
		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 1 || tickets[0].URL != dependent.URL {
			t.Fatalf("tickets = %+v, want only the dependent left", tickets)
		}
		if len(tickets[0].BlockedBy) != 0 {
			t.Errorf("dependent's blocked_by = %v, want the merged blocker pruned", tickets[0].BlockedBy)
		}
	})

	t.Run("succeeds when the worktree is already gone", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}

		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		events := reconciletest.Events(t, f.store, "")
		if hasEvent(events, "remove_worktree_refused", "no worktree for cc-1") {
			t.Error("a merged ticket with no observed worktree must not refuse")
		}
		if !hasEvent(events, "worktree_removed", "") {
			t.Error("no worktree_removed event")
		}

		if calls := f.forge.Calls("CloseIssue"); len(calls) != 1 || calls[0].Issue != f.ticket.URL {
			t.Errorf("CloseIssue calls = %+v, want one close for %s", calls, f.ticket.URL)
		}

		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 0 {
			t.Errorf("tickets = %+v, want the row dropped even though the worktree was already gone", tickets)
		}
	})

	t.Run("succeeds for a withdrawn row", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-2")
		blocker := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "repo", Branch: "cc-1"}
		dependent := storepkg.Ticket{URL: f.ticket.URL, Repo: "repo", Branch: "cc-2", BlockedBy: []string{blocker.URL}}
		if err := f.store.UpsertTickets(t.Context(), []storepkg.Ticket{blocker, dependent}); err != nil {
			t.Fatalf("UpsertTickets(blocker, dependent): %v", err)
		}

		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-2"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Closed}},
		}

		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}
		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Error("a withdrawn row must be removable too")
		}

		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 1 || tickets[0].URL != blocker.URL {
			t.Errorf("tickets = %+v, want only the dependent dropped, the blocker left alone", tickets)
		}
	})

	t.Run("clears a failed no-commit row whose issue is already closed without closing it again", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		obs := derive.Observation{
			Worktrees:    map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			ClosedIssues: map[derive.TicketURL]bool{derive.TicketURL(f.ticket.URL): true},
		}

		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}
		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Error("a failed no-commit row with a closed issue must be removable")
		}
		if calls := f.forge.Calls("CloseIssue"); len(calls) != 0 {
			t.Errorf("CloseIssue calls = %+v, want none for an issue already closed", calls)
		}
		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 0 {
			t.Errorf("tickets = %+v, want the row withdrawn", tickets)
		}
	})

	t.Run("tears down before closing the issue, and retries a failed close", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		f.forgeOption = loop.WithForge(failingCloseIssue{f.forge})
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}

		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Error("the worktree should already be torn down before the issue close is even attempted")
		}
		events := reconciletest.Events(t, f.store, "")
		if !hasEvent(events, "remove_worktree_refused", "forge refused") {
			t.Error("no remove_worktree_refused event naming the issue close failure")
		}
		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 1 {
			t.Errorf("tickets = %+v, want the row left in place to retry the close", tickets)
		}
	})

	t.Run("keeps the row when removal fails", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		f.failRemove = true
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}
		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}
		if _, err := os.Stat(f.worktreePath); err != nil {
			t.Errorf("worktree after failed remove: %v, want it preserved", err)
		}
		events := reconciletest.Events(t, f.store, "")
		if !hasEvent(events, "remove_worktree_refused", "forge refused") {
			t.Errorf("events = %+v, want a refused remove", events)
		}
		if calls := f.forge.Calls("CloseIssue"); len(calls) != 0 {
			t.Errorf("CloseIssue calls = %+v, want none before removal succeeds", calls)
		}
		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 1 || tickets[0].URL != f.ticket.URL {
			t.Errorf("tickets after failed remove = %+v, want the ticket retained", tickets)
		}
	})

	t.Run("forces past tp when the ref is pruned but the tip matches", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		tip := gittest.Run(t, f.worktreePath, "rev-parse", "HEAD")
		push := storepkg.Push{
			Ticket: derive.TicketURL(f.ticket.URL), Tip: derive.SHA(tip), BaseSHA: "basesha", BaseBranch: "main", At: f.at,
		}
		if err := f.store.RecordPush(t.Context(), push); err != nil {
			t.Fatalf("RecordPush(%q): %v", f.ticket.URL, err)
		}
		gittest.Run(t, f.repoPath, "update-ref", "-d", "refs/remotes/origin/cc-1")

		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}
		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		if _, err := os.Stat(f.worktreePath); !os.IsNotExist(err) {
			t.Error("a branch at its last pushed tip, with the remote ref pruned, must still be removable")
		}
		events := reconciletest.Events(t, f.store, "")
		if !hasEvent(events, "worktree_removed", "forced") {
			t.Error("no worktree_removed event recording that removal was forced")
		}
		tickets, err := f.store.Tickets(t.Context())
		if err != nil {
			t.Fatalf("Tickets(): %v", err)
		}
		if len(tickets) != 0 {
			t.Errorf("tickets = %+v, want the row dropped", tickets)
		}
	})

	t.Run("at the merged head despite a stale recorded push", func(t *testing.T) {
		t.Parallel()
		removeAtMergedHead := func(t *testing.T, advance bool) (worktreeKept, refusedUnpushed bool) {
			t.Helper()
			f := newRemoveWorktreeFixture(t, "cc-1")
			head := gittest.Run(t, f.worktreePath, "rev-parse", "HEAD")
			stale := storepkg.Push{
				Ticket: derive.TicketURL(f.ticket.URL), Tip: "stale", BaseSHA: "basesha", BaseBranch: "main", At: f.at,
			}
			if err := f.store.RecordPush(t.Context(), stale); err != nil {
				t.Fatalf("RecordPush(%q): %v", f.ticket.URL, err)
			}
			gittest.Run(t, f.repoPath, "update-ref", "-d", "refs/remotes/origin/cc-1")
			if advance {
				gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "after the merged head")
			}

			obs := derive.Observation{
				Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
				PRs: map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged,
					HeadOid: derive.SHA(head)}},
			}
			if err := f.requestRemoveWorktree(t, obs); err != nil {
				t.Fatalf("RunOnce: %v", err)
			}

			_, err := os.Stat(f.worktreePath)
			return err == nil, hasEvent(reconciletest.Events(t, f.store, ""), "remove_worktree_refused", "unpushed")
		}

		t.Run("tip equals the merged head", func(t *testing.T) {
			t.Parallel()
			kept, refused := removeAtMergedHead(t, false)
			if kept || refused {
				t.Errorf("worktree present = %v, refused for unpushed commits = %v, want it removed unrefused", kept, refused)
			}
		})

		t.Run("tip ahead of the merged head", func(t *testing.T) {
			t.Parallel()
			kept, refused := removeAtMergedHead(t, true)
			if !kept || !refused {
				t.Errorf("worktree present = %v, refused for unpushed commits = %v, want it kept and refused", kept, refused)
			}
		})
	})

	t.Run("a refusal names the unpushed commits and a removal records the proven tip", func(t *testing.T) {
		t.Parallel()
		f := newRemoveWorktreeFixture(t, "cc-1")
		gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "not pushed")
		unpushed := gittest.Run(t, f.worktreePath, "rev-parse", "HEAD")
		obs := derive.Observation{
			Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
			PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: derive.Merged}},
		}
		if err := f.requestRemoveWorktree(t, obs); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}

		refusals := reconciletest.Events(t, f.store, storepkg.EventRemoveWorktreeRefused)
		if len(refusals) != 1 {
			t.Fatalf("remove_worktree_refused events = %d, want 1", len(refusals))
		}
		var payload storepkg.RemoveWorktreeRefusedPayload
		if err := json.Unmarshal([]byte(refusals[0].Detail), &payload); err != nil {
			t.Fatalf("decode refusal %q: %v", refusals[0].Detail, err)
		}
		want := []kernel.SHA{kernel.SHA(unpushed)}
		if diff := cmp.Diff(want, payload.Unpushed); diff != "" {
			t.Errorf("refusal unpushed (-want +got):\n%s", diff)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name   string
			pr     derive.PRState
			setup  func(t *testing.T, f removeWorktreeFixture)
			reason string
		}{
			{
				name: "dirty worktree", pr: derive.Merged, reason: "dirty",
				setup: func(t *testing.T, f removeWorktreeFixture) {
					t.Helper()
					if err := os.WriteFile(filepath.Join(f.worktreePath, "scratch.txt"), []byte("oops\n"), 0o600); err != nil {
						t.Fatalf("WriteFile(scratch.txt): %v", err)
					}
				},
			},
			{
				name: "unpushed commits", pr: derive.Merged, reason: "unpushed",
				setup: func(t *testing.T, f removeWorktreeFixture) {
					t.Helper()
					gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "not pushed")
				},
			},
			{
				name: "pruned ref and a tip that moved past the last push", pr: derive.Merged, reason: "unpushed",
				setup: func(t *testing.T, f removeWorktreeFixture) {
					t.Helper()
					tip := gittest.Run(t, f.worktreePath, "rev-parse", "HEAD")
					push := storepkg.Push{
						Ticket: derive.TicketURL(f.ticket.URL), Tip: derive.SHA(tip), BaseSHA: "basesha", BaseBranch: "main",
						At: f.at,
					}
					if err := f.store.RecordPush(t.Context(), push); err != nil {
						t.Fatalf("RecordPush(%q): %v", f.ticket.URL, err)
					}
					gittest.Run(t, f.repoPath, "update-ref", "-d", "refs/remotes/origin/cc-1")
					gittest.Run(t, f.worktreePath, "commit", "-q", "--allow-empty", "-m", "diverged after prune")
				},
			},
			{
				name: "open row, neither merged nor withdrawn", pr: derive.Open, reason: "neither merged nor withdrawn",
				setup: func(*testing.T, removeWorktreeFixture) {},
			},
			{
				name: "a ticket awaiting input", pr: derive.Merged, reason: "awaiting an answer",
				setup: func(t *testing.T, f removeWorktreeFixture) {
					t.Helper()
					dispositionAs(t, f.store, f.ticket.URL, derive.OutcomeAsked, f.at.Add(time.Second))
				},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				f := newRemoveWorktreeFixture(t, "cc-1")
				tt.setup(t, f)
				obs := derive.Observation{
					Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): f.worktreePath},
					PRs:       map[derive.BranchRef]derive.PR{branchRef("repo", "cc-1"): {State: tt.pr}},
				}

				if err := f.requestRemoveWorktree(t, obs); err != nil {
					t.Fatalf("RunOnce: %v", err)
				}
				if _, err := os.Stat(f.worktreePath); err != nil {
					t.Fatalf("a refused worktree must never be removed: %v", err)
				}
				events := reconciletest.Events(t, f.store, "")
				if !hasEvent(events, "remove_worktree_refused", tt.reason) {
					t.Errorf("no remove_worktree_refused event naming %q", tt.reason)
				}
			})
		}
	})
}
