package loop_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func planInput(t *testing.T, store *storepkg.Store) derive.Input {
	t.Helper()
	in, err := store.PlanInput(t.Context())
	if err != nil {
		t.Fatalf("PlanInput: %v", err)
	}
	return in
}

var fixRef = workflow.Ref{Name: "v1", Revision: 1}

func pinFixWorkflow(t *testing.T, store *storepkg.Store, ticketURL string, at time.Time) {
	t.Helper()
	launch := storepkg.LaunchRequest{
		Ticket: ticketURL, PromptHash: "hash-1", Group: "group-" + ticketURL, At: at, Workflow: fixRef,
	}
	if err := store.QueueLaunch(t.Context(), launch); err != nil {
		t.Fatalf("QueueLaunch(%q): %v", ticketURL, err)
	}
	if err := store.ApplyLaunches(t.Context(), at); err != nil {
		t.Fatalf("ApplyLaunches: %v", err)
	}
}

func dispositionAsPushed(t *testing.T, store *storepkg.Store, ticketURL string, at time.Time) {
	t.Helper()
	dispositionAsPushedUnder(t, store, ticketURL, at, defaultRef)
}

func dispositionAsPushedUnder(t *testing.T, store *storepkg.Store, ticketURL string, at time.Time, ref workflow.Ref) {
	t.Helper()
	runID, _, err := store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
		Ticket: ticketURL, Kind: "agent", PromptHash: "hash-1", Workflow: ref,
	})
	if err != nil {
		t.Fatalf("InsertRunSkeleton: %v", err)
	}
	spawn := storepkg.Spawn{RunID: derive.RunID(runID), Pgid: 111, StartedAt: at, LogPath: "/state/runs/1.jsonl"}
	if err := store.RecordSpawn(t.Context(), spawn); err != nil {
		t.Fatalf("RecordSpawn: %v", err)
	}
	if err := store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(runID), Outcome: derive.OutcomePush, ExitCode: option.Some(0),
		Cost: option.None[float64](), EndedAt: at,
	}); err != nil {
		t.Fatalf("RecordDisposition: %v", err)
	}
}

func (f *pushFixture) seedAgentPush(t *testing.T) {
	t.Helper()
	gittest.Commit(t, f.Worktree, "agent.txt", "agent was here\n")
	dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
}

func (f *pushFixture) pushedTip(t *testing.T) derive.SHA {
	t.Helper()
	tips, err := f.Store.PushedTips(t.Context())
	if err != nil {
		t.Fatalf("LastPushedTips: %v", err)
	}
	return tips[derive.TicketURL(f.Ticket.URL)]
}

func TestPush(t *testing.T) {
	t.Parallel()

	t.Run("pushes and opens one PR, then stays idempotent", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAgentPush(t)
		f.tick(t)

		if !gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Fatal("origin has no cc-1, want it pushed")
		}
		pr, ok := openPRs(t, f.Forge)["cc-1"]
		if !ok || pr.BaseRef != "main" || pr.IsDraft {
			t.Errorf("PR on cc-1 = %+v, %v, want a non-draft PR on main", pr, ok)
		}
		if f.pushedTip(t) == "" {
			t.Error("LastPushedTips() has no tip, want the push recorded")
		}

		f.tick(t)
		if got := len(f.Forge.Calls("CreatePR")); got != 1 {
			t.Errorf("Create calls after a second tick = %d, want 1", got)
		}
	})

	t.Run("refuses a policy hit, never pushes and never retries", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		gittest.Commit(t, f.Worktree, ".mergify.yml", "name: x\n")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		f.tick(t)

		if gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Error("origin has cc-1, want nothing pushed")
		}
		facts, err := f.Store.PushFacts(t.Context())
		if err != nil {
			t.Fatalf("PushFacts: %v", err)
		}
		fact := facts[derive.TicketURL(f.Ticket.URL)]
		if !fact.Refused || len(fact.Denied) != 1 || fact.Denied[0].Path != ".mergify.yml" {
			t.Errorf("PushFacts() = %+v, want refused at .mergify.yml", fact)
		}
		f.tick(t)
		if got := reconciletest.Events(t, f.Store, "push_refused"); len(got) != 1 || got[0].TicketURL != f.Ticket.URL {
			t.Errorf("push_refused events after two ticks = %+v, want one for %s", got, f.Ticket.URL)
		}
	})

	t.Run("refuses a denied path whatever its name or history", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name   string
			commit func(t *testing.T, worktree string)
			want   string
		}{
			{
				name: "non-ASCII name",
				commit: func(t *testing.T, worktree string) {
					t.Helper()
					gittest.Commit(t, worktree, ".envé", "secret\n")
				},
				want: ".envé",
			},
			{
				name: "added then deleted",
				commit: func(t *testing.T, worktree string) {
					t.Helper()
					gittest.Commit(t, worktree, ".npmrc", "secret\n")
					gittest.Run(t, worktree, "rm", "-q", ".npmrc")
					gittest.Run(t, worktree, "commit", "-q", "-m", "drop secret")
				},
				want: ".npmrc",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				f := newPushFixture(t)
				tt.commit(t, f.Worktree)
				f.seedAgentPush(t)
				f.tick(t)

				if gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
					t.Error("origin has cc-1, want nothing pushed")
				}
				facts, err := f.Store.PushFacts(t.Context())
				if err != nil {
					t.Fatalf("PushFacts: %v", err)
				}
				fact := facts[derive.TicketURL(f.Ticket.URL)]
				if !fact.Refused || len(fact.Denied) != 1 || fact.Denied[0].Path != tt.want {
					t.Errorf("PushFacts() = %+v, want refused at %s", fact, tt.want)
				}
			})
		}
	})

	t.Run("pushes a protected path", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		gittest.Commit(t, f.Worktree, ".github/workflows/x.yml", "name: x\n")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		f.tick(t)

		if !gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Error("origin has no cc-1, want a protected-path diff pushed")
		}
	})

	t.Run("records the protected paths with their line counts", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		gittest.Commit(t, f.Worktree, "package.json", "{\n\"a\": 1,\n\"b\": 2\n}\n")
		gittest.Commit(t, f.Worktree, "package.json", "{\n\"a\": 1,\n\"c\": 3\n}\n")
		f.seedAgentPush(t)
		f.tick(t)

		pushes := planInput(t, f.Store).Verdict.PushRows
		want := []delivery.PathMatch{{Path: "package.json", Rule: "**/package.json", Tier: delivery.TierProtected, Added: 4}}
		if diff := cmp.Diff(want, pushes[derive.TicketURL(f.Ticket.URL)].Protected); diff != "" {
			t.Errorf("LatestPushes().Protected mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("opens a protected PR with the label and section", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		gittest.Commit(t, f.Worktree, ".github/workflows/ci.yaml", "name: x\n")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		f.tick(t)

		calls := f.Forge.Calls("CreatePR")
		if len(calls) != 1 {
			t.Fatalf("Create calls = %d, want 1", len(calls))
		}
		if diff := cmp.Diff([]string{delivery.ProtectedLabel}, calls[0].Labels); diff != "" {
			t.Errorf("Create labels mismatch (-want +got):\n%s", diff)
		}
		if want := ".github/workflows/ci.yaml` (rule `.github/**`) +1 −0"; !strings.Contains(calls[0].Body, want) {
			t.Errorf("Create body = %q, want it to contain %q", calls[0].Body, want)
		}
	})

	t.Run("opens an ordinary PR with no label", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAgentPush(t)
		f.tick(t)

		calls := f.Forge.Calls("CreatePR")
		if len(calls) != 1 || len(calls[0].Labels) != 0 || strings.Contains(calls[0].Body, "Protected paths") {
			t.Errorf("Create calls = %+v, want one with no labels and no protected section", calls)
		}
	})

	t.Run("rewrites the body and labels once when an open PR gains a protected path", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.Obs.PRs[branchRef("repo", "cc-1")] = derive.PR{Number: 7, HeadRef: "cc-1", State: derive.Open}
		gittest.Commit(t, f.Worktree, ".github/workflows/ci.yaml", "name: x\n")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		f.tick(t)

		edits := f.Forge.Calls("EditPR")
		if len(edits) != 1 || edits[0].Number != 7 || !strings.Contains(edits[0].Body, "## Protected paths") ||
			!slices.Equal(edits[0].Labels, []string{delivery.ProtectedLabel}) {
			t.Fatalf("EditPR calls = %+v, want one on #7 with the section and label", edits)
		}
		if got := len(f.Forge.Calls("Comment")); got != 0 {
			t.Errorf("Comment calls = %d, want 0", got)
		}

		gittest.Commit(t, f.Worktree, "agent.txt", "more\n")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt.Add(time.Minute))
		f.tick(t)
		if got := len(f.Forge.Calls("EditPR")); got != 1 {
			t.Errorf("EditPR calls after a push with the same set = %d, want 1", got)
		}
	})

	t.Run("records no protected paths for an ordinary push", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAgentPush(t)
		f.tick(t)

		pushes := planInput(t, f.Store).Verdict.PushRows
		if got := pushes[derive.TicketURL(f.Ticket.URL)].Protected; len(got) != 0 {
			t.Errorf("LatestPushes().Protected = %+v, want none", got)
		}
	})

	t.Run("adopts an existing open PR rather than duplicating it", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAgentPush(t)
		f.Obs.PRs[branchRef("repo", "cc-1")] = derive.PR{Number: 7, HeadRef: "cc-1", State: derive.Open}
		f.tick(t)

		if !gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Error("origin has no cc-1, want it pushed")
		}
		if got := openPRs(t, f.Forge); len(got) != 0 {
			t.Errorf("PRs = %+v, want none", got)
		}
		if f.pushedTip(t) == "" {
			t.Error("LastPushedTips() has no tip, want the push recorded")
		}
	})

	t.Run("a failed PR create is not retried until retry-push", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAgentPush(t)
		f.reset(testAt, runner.ProcessRunner{}, loop.WithForge(failingCreate{f.Forge}))
		f.tick(t)

		if !gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Fatal("origin has no cc-1, want the branch pushed though the PR create failed")
		}
		facts, err := f.Store.PushFacts(t.Context())
		if err != nil {
			t.Fatalf("PushFacts: %v", err)
		}
		if !facts[derive.TicketURL(f.Ticket.URL)].Failed || f.pushedTip(t) != "" {
			t.Fatalf("after a failed create: failed = %v, tip = %q, want failed and no tip",
				facts[derive.TicketURL(f.Ticket.URL)].Failed, f.pushedTip(t))
		}
		f.tick(t)
		if got := len(f.Forge.Calls("CreatePR")); got != 1 {
			t.Errorf("Create calls after an automatic tick = %d, want 1", got)
		}

		f.reset(testAt, runner.ProcessRunner{})
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: "retry-push", At: testAt.Add(time.Second),
		})
		f.tick(t)

		if got := len(f.Forge.Calls("CreatePR")); got != 2 {
			t.Fatalf("Create calls after retry-push = %d, want 2", got)
		}
		if f.pushedTip(t) == "" {
			t.Error("LastPushedTips() has no tip after a successful retry-push")
		}
		pending, err := f.Store.PendingIntents(t.Context(), "retry-push")
		if err != nil {
			t.Fatalf("PendingVerbIntents: %v", err)
		}
		if len(pending) != 0 {
			t.Errorf("PendingVerbIntents(retry-push) = %+v, want none", pending)
		}
		if rec := intentOf(t, f.Store, derive.VerbRetryPush); rec.Outcome != derive.IntentDone {
			t.Errorf("retry-push outcome = %q, want %q", rec.Outcome, derive.IntentDone)
		}
	})

	t.Run("a retry-push whose create fails ends failed with the error", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		gittest.Commit(t, f.Worktree, "agent.txt", "agent was here\n")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		f.reset(testAt, runner.ProcessRunner{}, loop.WithForge(failingCreate{f.Forge}))
		f.tick(t)
		if _, err := f.Store.Queue(t.Context(), storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbRetryPush, At: testAt.Add(time.Second),
		}); err != nil {
			t.Fatalf("QueueVerbIntent(retry-push): %v", err)
		}
		f.tick(t)

		rec := intentOf(t, f.Store, derive.VerbRetryPush)
		if rec.Outcome != derive.IntentFailed || !strings.Contains(rec.Detail, "forge refused") {
			t.Errorf("retry-push record = outcome %q, detail %q, want failed with the forge error", rec.Outcome, rec.Detail)
		}
	})

	t.Run("a ticket whose branch was removed ticks without error", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		gittest.Commit(t, f.Worktree, "agent.txt", "agent was here\n")
		gittest.Run(t, f.Repo, "push", "-q", "origin", "cc-1")
		dispositionAsPushed(t, f.Store, f.Ticket.URL, testAt)
		tip := f.head(t, f.Repo, "refs/heads/cc-1")
		push := storepkg.Push{
			Ticket: derive.TicketURL(f.Ticket.URL), Tip: derive.SHA(tip), BaseSHA: derive.SHA(tip), BaseBranch: "main",
			At: testAt,
		}
		if err := f.Store.RecordPush(t.Context(), push); err != nil {
			t.Fatalf("RecordPush: %v", err)
		}
		gittest.Run(t, f.Repo, "worktree", "remove", "--force", f.Worktree)
		gittest.Run(t, f.Repo, "branch", "-D", "cc-1")
		delete(f.Obs.Worktrees, branchRef("repo", "cc-1"))

		f.tick(t)
		f.tick(t)
	})

	t.Run("an unreadable settings file skips the repo and records the error", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		f.seedAgentPush(t)
		f.Obs.SettingsErrors = map[string]string{"repo": "line 2: unknown key \"stackin\""}
		f.tick(t)

		if gittest.HasRef(t, f.Origin, "refs/heads/cc-1") {
			t.Error("origin has cc-1, want nothing pushed for a repo whose settings can't be read")
		}
		lastErr, err := f.Store.LastError(t.Context())
		if err != nil || lastErr.IsNone() {
			t.Fatalf("LastError() = %v, %v, want an error", lastErr, err)
		}
	})
}
