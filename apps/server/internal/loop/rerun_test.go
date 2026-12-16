package loop_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner/runnertest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

const v0Revised = `apiVersion: ccx/v1
kind: Workflow
name: v0
factory:
  messages: implement
  steps:
    - name: implement
      resumes: false
`

func ranOnRevisionOne(t *testing.T) (*pushFixture, *factory.Module) {
	t.Helper()
	f := newPushFixture(t)
	fac := factory.New(cctest.Pool(f.Store), time.Now)
	runID, _, err := f.Store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
		Ticket: f.Ticket.URL, Kind: "agent", PromptHash: "hash-1", Workflow: defaultRef, Step: "implement",
	})
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	if err := f.Store.RecordSpawn(t.Context(), storepkg.Spawn{
		RunID: derive.RunID(runID), Pgid: 111, StartedAt: testAt, LogPath: "/state/runs/1.jsonl",
	}); err != nil {
		t.Fatalf("RecordSpawn: %v", err)
	}
	if err := f.Store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(runID), Outcome: derive.OutcomeFailed, ExitCode: option.Some(1),
		Cost: option.None[float64](), EndedAt: testAt,
	}); err != nil {
		t.Fatalf("RecordDisposition: %v", err)
	}
	applied, err := fac.Apply(t.Context(), factory.ApplyInput{Document: []byte(v0Revised)})
	if err != nil || applied.Revision != 2 {
		t.Fatalf("Apply(v0 revised) = %+v, %v, want revision 2", applied, err)
	}
	return f, fac
}

func tickWithFactory(t *testing.T, f *pushFixture, fac *factory.Module) workflow.Ref {
	t.Helper()
	rec := reconcile.New(f.Store, noSpend{}, f.cfg, fac)
	f.reset(testAt.Add(time.Second), &runnertest.Runner{}, loop.WithReconcile(rec))
	f.tick(t)
	latest, err := f.Store.LatestRunsByTicket(t.Context())
	if err != nil {
		t.Fatalf("LatestRunsByTicket: %v", err)
	}
	return latest[derive.TicketURL(f.Ticket.URL)].Workflow
}

func TestReRun(t *testing.T) {
	t.Parallel()

	t.Run("a re-run after a new apply starts its pass on the current revision", func(t *testing.T) {
		t.Parallel()
		f, fac := ranOnRevisionOne(t)
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbReRun, At: testAt.Add(time.Second),
		})
		want := workflow.Ref{Name: "v0", Revision: 2}
		if got := tickWithFactory(t, f, fac); got != want {
			t.Errorf("re-run workflow = %+v, want %+v", got, want)
		}
	})

	t.Run("a re-run resolves the ticket's binding afresh", func(t *testing.T) {
		t.Parallel()
		f, fac := ranOnRevisionOne(t)
		toV1 := factory.Binding{Level: factory.LevelRepo, Target: f.Ticket.Repo, Workflow: "v1"}
		if err := fac.Bind(t.Context(), toV1); err != nil {
			t.Fatalf("Bind(repo → v1): %v", err)
		}
		reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
			Ticket: f.Ticket.URL, Verb: derive.VerbReRun, At: testAt.Add(time.Second),
		})
		if got := tickWithFactory(t, f, fac); got.Name != "v1" {
			t.Errorf("re-run workflow = %+v, want the newly bound v1", got)
		}
	})

	tests := []struct {
		name     string
		prepare  func(t *testing.T, f *pushFixture)
		wantPath func(f *pushFixture) string
	}{
		{
			name:     "existing worktree",
			prepare:  func(*testing.T, *pushFixture) {},
			wantPath: func(f *pushFixture) string { return f.Worktree },
		},
		{
			name: "gone worktree is cut afresh",
			prepare: func(t *testing.T, f *pushFixture) {
				t.Helper()
				gittest.Run(t, f.Repo, "worktree", "remove", "--force", f.Worktree)
				delete(f.Obs.Worktrees, branchRef("repo", "cc-1"))
			},
			wantPath: func(f *pushFixture) string {
				return filepath.Join(filepath.Dir(f.Repo), filepath.Base(f.Repo)+"-"+f.Ticket.Branch)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newPushFixture(t)
			firstRunID, _, err := f.Store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
				Ticket: f.Ticket.URL, Kind: "agent", PromptHash: "hash-1", Workflow: defaultRef,
			})
			if err != nil {
				t.Fatalf("InsertRunSkeleton: %v", err)
			}
			spawn := storepkg.Spawn{RunID: derive.RunID(firstRunID), Pgid: 111, StartedAt: testAt,
				LogPath: "/state/runs/1.jsonl"}
			if err := f.Store.RecordSpawn(t.Context(), spawn); err != nil {
				t.Fatalf("RecordSpawn: %v", err)
			}
			if err := f.Store.RecordDisposition(t.Context(), storepkg.Disposition{
				RunID: derive.RunID(firstRunID), Outcome: derive.OutcomeFailed, ExitCode: option.Some(1),
				Cost: option.None[float64](), EndedAt: testAt,
			}); err != nil {
				t.Fatalf("RecordDisposition: %v", err)
			}
			reconciletest.Verb(t, f.Store, storepkg.VerbRequest{
				Ticket: f.Ticket.URL, Verb: "re-run", At: testAt.Add(time.Second),
			})
			tt.prepare(t, f)
			fake := &runnertest.Runner{}
			f.reset(testAt.Add(time.Second), fake)
			f.tick(t)

			spawns := fake.Spawns()
			if len(spawns) != 1 {
				t.Fatalf("spawns = %d, want 1", len(spawns))
			}
			want := tt.wantPath(f)
			want, err = filepath.EvalSymlinks(want)
			if err != nil {
				t.Fatalf("EvalSymlinks(want worktree): %v", err)
			}
			got, err := filepath.EvalSymlinks(spawns[0].WorktreePath)
			if err != nil {
				t.Fatalf("EvalSymlinks(spawn worktree): %v", err)
			}
			if got != want {
				t.Errorf("re-run worktree = %q, want %q", got, want)
			}
			if want := filepath.Join(f.ws.RunsDir, "2.system.md"); spawns[0].SystemPromptPath != want {
				t.Errorf("system prompt path = %q, want %q", spawns[0].SystemPromptPath, want)
			}
			latest, err := f.Store.LatestRunsByTicket(t.Context())
			if err != nil {
				t.Fatalf("LatestRunsByTicket: %v", err)
			}
			summary, ok := latest[derive.TicketURL(f.Ticket.URL)]
			if !ok {
				t.Fatal("no run recorded after re-run")
			}
			if summary.ID == firstRunID {
				t.Error("re-run must create a second runs row, not reuse the first")
			}
			if summary.Outcome.IsSome() {
				t.Error("the freshly spawned re-run must not already have an outcome")
			}
			rec := intentOf(t, f.Store, derive.VerbReRun)
			if rec.Run != option.Some(summary.ID) || rec.Outcome != derive.IntentInProgress {
				t.Errorf("re-run record = run %v, outcome %q, want the spawned run %d and no outcome",
					rec.Run, rec.Outcome, summary.ID)
			}
			if events := reconciletest.Events(t, f.Store, "re_run_refused"); len(events) != 0 {
				t.Errorf("re-run refusals = %+v, want none", events)
			}
			pending, err := f.Store.PendingIntents(t.Context(), "re-run")
			if err != nil {
				t.Fatalf("PendingVerbIntents: %v", err)
			}
			if len(pending) != 0 {
				t.Errorf("pending re-run intents = %+v, want none: consumed", pending)
			}
		})
	}

	t.Run("five queued against max_agents three start three and hold two", func(t *testing.T) {
		t.Parallel()
		tickets := []storepkg.Ticket{
			sandboxTicket("1"), sandboxTicket("2"), sandboxTicket("3"), sandboxTicket("4"), sandboxTicket("5"),
		}
		f := newLoopFixture(t, withMaxAgents(3), withTickets(tickets...))
		for i, ticket := range tickets {
			runID, _, err := f.Store.InsertSessionRunSkeleton(t.Context(), storepkg.RunSkeleton{
				Ticket: ticket.URL, Kind: "agent", PromptHash: composeHash(ticket.URL), Workflow: defaultRef,
			})
			if err != nil {
				t.Fatalf("InsertSessionRunSkeleton(%q): %v", ticket.URL, err)
			}
			spawn := storepkg.Spawn{RunID: derive.RunID(runID), Pgid: 100 + i, StartedAt: testAt,
				LogPath: "/state/runs/old.jsonl"}
			if err := f.Store.RecordSpawn(t.Context(), spawn); err != nil {
				t.Fatalf("RecordSpawn(%d): %v", runID, err)
			}
			if err := f.Store.RecordDisposition(t.Context(), storepkg.Disposition{
				RunID: derive.RunID(runID), Outcome: derive.OutcomeFailed, ExitCode: option.Some(1),
				Cost: option.None[float64](), EndedAt: testAt,
			}); err != nil {
				t.Fatalf("RecordDisposition(%d): %v", runID, err)
			}
			reconciletest.Verb(t, f.Store, storepkg.VerbRequest{Ticket: ticket.URL, Verb: "re-run", At: testAt})
		}
		pending := func() int {
			intents, err := f.Store.PendingIntents(t.Context(), "re-run")
			if err != nil {
				t.Fatalf("PendingVerbIntents: %v", err)
			}
			return len(intents)
		}

		f.Tick(t)
		if got, want := len(f.Fake.Spawns()), 3; got != want {
			t.Errorf("spawns after the first tick = %d, want %d", got, want)
		}
		if got, want := pending(), 2; got != want {
			t.Errorf("pending re-runs after the first tick = %d, want %d", got, want)
		}

		f.Tick(t)
		if got, want := len(f.Fake.Spawns()), 3; got != want {
			t.Errorf("spawns while all three agents run = %d, want %d", got, want)
		}

		f.Fake.Exit(1, 0)
		f.Tick(t)
		if got, want := len(f.Fake.Spawns()), 4; got != want {
			t.Errorf("spawns after one agent exits = %d, want %d", got, want)
		}
		if got, want := pending(), 1; got != want {
			t.Errorf("pending re-runs after one agent exits = %d, want %d", got, want)
		}
	})
}
