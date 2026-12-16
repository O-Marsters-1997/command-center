package loop_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

type followUpCase struct {
	startSession    bool
	writeTranscript bool
}

type followUpResult struct {
	spawn     runner.SpawnConfig
	sessionID string
	row       storepkg.RunDetails
	runsDir   string
}

func followUpAfterAgentRun(t *testing.T, tc followUpCase) followUpResult {
	t.Helper()
	root, repoPath := repoWithOrigin(t)
	worktreePath := cutWorktree(t, repoPath, "cc-1")
	store := openStore(t)
	ticket := storepkg.Ticket{URL: "sandbox://CC-1", Repo: "repo", Branch: "cc-1"}
	if err := store.UpsertTickets(t.Context(), []storepkg.Ticket{ticket}); err != nil {
		t.Fatalf("UpsertTickets(%q): %v", ticket.URL, err)
	}
	agentRunID, sessionID, err := store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
		Ticket:     ticket.URL,
		Kind:       "agent",
		PromptHash: "hash-1",
		Session:    storepkg.RunSession{StartNew: tc.startSession},
		Workflow:   defaultRef,
		Step:       "implement",
	})
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton(%q): %v", ticket.URL, err)
	}
	spawn := storepkg.Spawn{RunID: derive.RunID(agentRunID), Pgid: 999, StartedAt: testAt, LogPath: "/state/runs/1.jsonl"}
	if err := store.RecordSpawn(t.Context(), spawn); err != nil {
		t.Fatalf("RecordSpawn(%d): %v", agentRunID, err)
	}
	if err := store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(agentRunID), Outcome: derive.OutcomeFailed, ExitCode: option.None[int](),
		Cost: option.None[float64](), EndedAt: testAt,
	}); err != nil {
		t.Fatalf("RecordDisposition(%d): %v", agentRunID, err)
	}
	cfg, ws := testConfigAndWorkspace(t, root, 0, nil)
	cfg.ClaudeProjectsDir = t.TempDir()
	if tc.writeTranscript {
		project := filepath.Join(cfg.ClaudeProjectsDir, "-some-project")
		if err := os.MkdirAll(project, 0o700); err != nil {
			t.Fatalf("MkdirAll(%q): %v", project, err)
		}
		if err := os.WriteFile(filepath.Join(project, sessionID+".jsonl"), []byte("{}\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(transcript): %v", err)
		}
	}
	reconciletest.Verb(t, store, storepkg.VerbRequest{
		Ticket: ticket.URL, Verb: derive.VerbFollowUp, Payload: "now fix the other test", At: testAt,
	})
	obs := derive.Observation{
		Worktrees: map[derive.BranchRef]string{branchRef("repo", "cc-1"): worktreePath},
		PRs:       map[derive.BranchRef]derive.PR{},
	}
	fake := &runnertest.Runner{}
	lp := newLoop(store, observing(obs), fixedClock(testAt), cfg, ws, fake)
	runOnce(t, lp)
	spawns := fake.Spawns()
	if len(spawns) != 1 {
		t.Fatalf("spawns = %d, want 1", len(spawns))
	}
	latest, err := store.LatestRunsByTicket(t.Context())
	if err != nil {
		t.Fatalf("LatestRunsByTicket(): %v", err)
	}
	row, err := store.RunDetails(t.Context(), latest[derive.TicketURL(ticket.URL)].ID)
	if err != nil {
		t.Fatalf("RunDetails(%q): %v", ticket.URL, err)
	}
	return followUpResult{spawn: spawns[0], sessionID: sessionID, row: row, runsDir: ws.RunsDir}
}

func TestFollowUp(t *testing.T) {
	t.Parallel()

	t.Run("a follow-up after a new apply keeps the pass's revision", func(t *testing.T) {
		t.Parallel()
		f, fac := ranOnRevisionOne(t)
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: "fix the test", At: testAt.Add(time.Second),
		})
		if got := tickWithFactory(t, f, fac); got != defaultRef {
			t.Errorf("follow-up workflow = %+v, want the pass's %+v", got, defaultRef)
		}
	})

	t.Run("writes review comments as the run's attachment and names its path", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		reconciletest.Disposed(t, f.Store, f.Ticket.URL, derive.RunKindAgent, testAt, 0)
		payload, err := storepkg.FollowUpPayload{Message: "mind the API", Comments: []derive.ReviewComment{
			{Path: "a.go", Line: 3, Side: derive.SideNew, Hunk: "@@ -1 +1 @@\n+x", Body: "why"},
			{Path: "b.go", Line: 9, Side: derive.SideOld, Hunk: "@@ -9 +9 @@\n-y", Body: "keep"},
		}}.Encode()
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: payload, At: testAt,
		})
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 {
			t.Fatalf("spawns = %d, want 1", len(spawns))
		}
		path := filepath.Join(f.ws.RunsDir, "2.review-comments.json")
		var got []derive.ReviewComment
		if err := json.Unmarshal(readFile(t, path), &got); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		want := []derive.ReviewComment{
			{Path: "a.go", Line: 3, Side: derive.SideNew, Hunk: "@@ -1 +1 @@\n+x", Body: "why"},
			{Path: "b.go", Line: 9, Side: derive.SideOld, Hunk: "@@ -9 +9 @@\n-y", Body: "keep"},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("attachment mismatch (-want +got):\n%s", diff)
		}
		prompt := spawns[0].Prompt
		if !strings.Contains(prompt, "`"+path+"`") || strings.Contains(prompt, "@@") ||
			strings.Contains(prompt, workflow.RunIDPlaceholder) {
			t.Errorf("prompt = %q, want the attachment path %q and no hunk or placeholder", prompt, path)
		}
	})

	t.Run("spawns a fresh run in the existing worktree with the typed prompt", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		reconciletest.Disposed(t, f.Store, f.Ticket.URL, derive.RunKindAgent, testAt, 0)
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: "now fix the other test", At: testAt,
		})
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 {
			t.Fatalf("spawns = %d, want 1", len(spawns))
		}
		spawned := spawns[0]
		if spawned.WorktreePath != f.Worktree || spawned.SystemPromptPath != "" {
			t.Errorf("spawn = worktree %q, system prompt %q, want %q and none", spawned.WorktreePath,
				spawned.SystemPromptPath, f.Worktree)
		}
		assertPromptGolden(t, "testdata/prompt-follow-up-fresh.golden.txt", spawned.Prompt, f.ws.RunsDir)
		latest, err := f.Store.LatestRunsByTicket(t.Context())
		if err != nil {
			t.Fatalf("LatestRunsByTicket: %v", err)
		}
		if kind := latest[derive.TicketURL(f.Ticket.URL)].Kind; kind != "follow_up" {
			t.Errorf("run kind = %q, want follow_up", kind)
		}
		if onDisk := readFile(t, filepath.Join(f.ws.RunsDir, "2.prompt")); string(onDisk) != spawned.Prompt {
			t.Errorf("stored prompt = %q, want the spawned prompt %q", onDisk, spawned.Prompt)
		}
		runs, err := f.Store.SessionRunsForTicket(t.Context(), f.Ticket.URL)
		if err != nil {
			t.Fatalf("SessionRunsForTicket: %v", err)
		}
		if len(runs) == 0 || runs[len(runs)-1].Prompt != spawned.Prompt {
			t.Errorf("SessionRunsForTicket(%q) = %+v, want the last run to keep the spawned prompt", f.Ticket.URL, runs)
		}
		pending, err := f.Store.PendingIntents(t.Context(), derive.VerbFollowUp)
		if err != nil {
			t.Fatalf("PendingVerbIntents: %v", err)
		}
		if len(pending) != 0 {
			t.Errorf("PendingVerbIntents(follow-up) = %+v, want none", pending)
		}
	})

	t.Run("spawns with the picked model and effort from a JSON payload", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		reconciletest.Disposed(t, f.Store, f.Ticket.URL, derive.RunKindAgent, testAt, 0)
		payload, err := storepkg.FollowUpPayload{Message: "now fix it", Model: "opus", Effort: workflow.EffortHigh}.Encode()
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: payload, At: testAt,
		})
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		spawns := fake.Spawns()
		if len(spawns) != 1 {
			t.Fatalf("spawns = %d, want 1", len(spawns))
		}
		if got := spawns[0]; got.Model != "opus" || got.Effort != option.Some(runner.Effort("high")) {
			t.Errorf("spawn = model %q effort %v, want opus and high", got.Model, got.Effort)
		}
	})

	t.Run("refuses with no worktree", func(t *testing.T) {
		t.Parallel()
		f := newPushFixture(t)
		delete(f.Obs.Worktrees, branchRef("repo", "cc-1"))
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbFollowUp, Payload: "do the thing", At: testAt,
		})
		fake := &runnertest.Runner{}
		f.reset(testAt, fake)
		f.tick(t)

		if got := len(fake.Spawns()); got != 0 {
			t.Fatalf("spawns = %d, want 0", got)
		}
		events := reconciletest.Events(t, f.Store, "follow_up_refused")
		if len(events) != 1 || events[0].TicketURL != f.Ticket.URL || !strings.Contains(events[0].Detail, "no worktree") {
			t.Errorf("follow_up_refused events = %+v, want one naming the missing worktree", events)
		}
	})

	t.Run("resumes the session when its transcript exists", func(t *testing.T) {
		t.Parallel()
		got := followUpAfterAgentRun(t, followUpCase{startSession: true, writeTranscript: true})

		if !got.spawn.Resume || got.spawn.SessionID != got.sessionID || got.row.SessionID != got.sessionID {
			t.Errorf("spawn = resume %v session %q, row session %q, want a resume of %q",
				got.spawn.Resume, got.spawn.SessionID, got.row.SessionID, got.sessionID)
		}
		if got.row.Message != "now fix the other test" {
			t.Errorf("run message = %q, want the owner's raw text", got.row.Message)
		}
		assertPromptGolden(t, "testdata/prompt-follow-up-resume.golden.txt", got.spawn.Prompt, got.runsDir)
	})

	t.Run("spawns fresh when the transcript is missing", func(t *testing.T) {
		t.Parallel()
		got := followUpAfterAgentRun(t, followUpCase{startSession: true})

		if got.spawn.Resume || got.spawn.SessionID == "" || got.spawn.SessionID == got.sessionID {
			t.Errorf("spawn = resume %v session %q, want a new session distinct from %q",
				got.spawn.Resume, got.spawn.SessionID, got.sessionID)
		}
		if got.row.Message != "now fix the other test" {
			t.Errorf("run message = %q, want the owner's raw text", got.row.Message)
		}
		assertPromptGolden(t, "testdata/prompt-follow-up-fresh.golden.txt", got.spawn.Prompt, got.runsDir)
	})

	t.Run("spawns fresh when the run had no session", func(t *testing.T) {
		t.Parallel()
		got := followUpAfterAgentRun(t, followUpCase{})

		if got.spawn.Resume {
			t.Error("spawn resumes, want a fresh run")
		}
		assertPromptGolden(t, "testdata/prompt-follow-up-fresh.golden.txt", got.spawn.Prompt, got.runsDir)
	})
}
