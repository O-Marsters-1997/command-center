package reconcile_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/usagetest"
)

var exportAll = cmp.Exporter(func(reflect.Type) bool { return true })

var at = time.Date(2026, 9, 28, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) (*reconcile.Module, *store.Store) {
	t.Helper()
	st := cctest.Store(t)
	return reconcile.New(st, usage.New(cctest.Pool(st), nil), nil), st
}

func TestModule_Load(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), at, 2)

	usagetest.Readings(t, cctest.Pool(st),
		agentlog.Reading{Window: agentlog.FiveHour, Utilization: 0.10, ResetsAt: at.Add(time.Hour), At: at.Add(-time.Hour)},
		agentlog.Reading{Window: agentlog.FiveHour, Utilization: 0.42, ResetsAt: at.Add(2 * time.Hour), At: at},
		agentlog.Reading{Window: agentlog.SevenDay, Utilization: 0.19, ResetsAt: at.Add(24 * time.Hour), At: at},
	)

	want, err := st.PlanInput(t.Context())
	if err != nil {
		t.Fatalf("PlanInput: %v", err)
	}
	want.FiveHour = 0.42
	got, err := m.Load(t.Context())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if diff := cmp.Diff(want, got, exportAll); diff != "" {
		t.Errorf("Load() mismatch against PlanInput (-want +got):\n%s", diff)
	}
	if len(got.Tickets) != 1 {
		t.Errorf("Load().Tickets = %d, want 1", len(got.Tickets))
	}
}

func TestModule_Frame(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.Verb(t, st, store.VerbRequest{
		Ticket: "sandbox://CC-1", Verb: derive.VerbKill, At: at, QueuedBy: derive.QueuedByOwner,
		HoldUntil: at.Add(time.Minute),
	})

	t.Run("splits an intent still held out of the pending ones", func(t *testing.T) {
		t.Parallel()
		f, err := m.Frame(t.Context(), at, derive.Observation{}, derive.Observation{})
		if err != nil {
			t.Fatalf("Frame: %v", err)
		}
		if got, want := len(f.Input.Held["sandbox://CC-1"]), 1; got != want {
			t.Errorf("held intents = %d, want %d", got, want)
		}
		if got := len(f.Input.Intents["sandbox://CC-1"]); got != 0 {
			t.Errorf("pending intents = %d, want 0", got)
		}
	})

	t.Run("derives under the configured limits", func(t *testing.T) {
		t.Parallel()
		limited, _ := open(t)
		limited.WithConfig(config.Config{MaxAgents: 1, MaxVerifies: 1})
		f, err := limited.Frame(t.Context(), at, derive.Observation{}, derive.Observation{})
		if err != nil {
			t.Fatalf("Frame: %v", err)
		}
		want := reconcile.FrameOf(f.Input, derive.Daemon{
			MaxAgents: 1, MaxVerifies: 1, Workflows: reconcile.Workflows(config.Workflows()),
		})
		if diff := cmp.Diff(want, f, exportAll); diff != "" {
			t.Errorf("Frame() under max_agents 1 mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("releases the intent once the hold has expired", func(t *testing.T) {
		t.Parallel()
		f, err := m.Frame(t.Context(), at.Add(time.Hour), derive.Observation{}, derive.Observation{})
		if err != nil {
			t.Fatalf("Frame: %v", err)
		}
		if got, want := len(f.Input.Intents["sandbox://CC-1"]), 1; got != want {
			t.Errorf("pending intents = %d, want %d", got, want)
		}
	})
}

func TestModule_Queue(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")

	id, err := m.Queue(t.Context(), reconcile.VerbRequest{
		Ticket: "sandbox://CC-1", Verb: derive.VerbKill, Payload: "stuck", At: at, QueuedBy: derive.QueuedByOwner,
	})
	if err != nil {
		t.Fatalf("Queue: %v", err)
	}
	want, err := st.PendingVerbIntents(t.Context(), derive.VerbKill)
	if err != nil {
		t.Fatalf("PendingVerbIntents: %v", err)
	}
	if len(want) != 1 || want[0].ID != id {
		t.Fatalf("PendingVerbIntents = %+v, want one intent with id %d", want, id)
	}
}

func TestModule_PendingIntents(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	id, err := st.QueueVerbIntent(t.Context(), store.VerbRequest{
		Ticket: "sandbox://CC-1", Verb: derive.VerbKill, Payload: "stuck", At: at, QueuedBy: derive.QueuedByOwner,
	})
	if err != nil {
		t.Fatalf("QueueVerbIntent: %v", err)
	}
	rows, err := st.PendingVerbIntents(t.Context(), derive.VerbKill)
	if err != nil {
		t.Fatalf("PendingVerbIntents: %v", err)
	}

	got, err := m.PendingIntents(t.Context(), derive.VerbKill)
	if err != nil {
		t.Fatalf("PendingIntents: %v", err)
	}
	want := []derive.Intent{{
		ID: id, Ticket: "sandbox://CC-1", Verb: derive.VerbKill, Payload: rows[0].Payload, HoldUntil: rows[0].HoldUntil,
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PendingIntents mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_Tickets(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")

	want, err := st.Tickets(t.Context())
	if err != nil {
		t.Fatalf("Tickets: %v", err)
	}
	got, err := m.Tickets(t.Context())
	if err != nil {
		t.Fatalf("m.Tickets: %v", err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Tickets mismatch (-want +got):\n%s", diff)
	}
	if len(got) != 1 {
		t.Errorf("Tickets() = %d rows, want 1", len(got))
	}
}

func TestModule_LatestRunsByTicket(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), at, 2)

	want, err := st.LatestRunsByTicket(t.Context())
	if err != nil {
		t.Fatalf("LatestRunsByTicket: %v", err)
	}
	got, err := m.LatestRunsByTicket(t.Context())
	if err != nil {
		t.Fatalf("m.LatestRunsByTicket: %v", err)
	}
	if diff := cmp.Diff(want, got, exportAll); diff != "" {
		t.Errorf("LatestRunsByTicket mismatch (-want +got):\n%s", diff)
	}
	if len(got) != 1 {
		t.Errorf("LatestRunsByTicket() = %d tickets, want 1", len(got))
	}
}

func TestModule_RunLifecycle(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")

	id, session, err := m.InsertSessionRunSkeleton(ctx, store.RunSkeleton{
		Ticket: "sandbox://CC-1", Kind: derive.RunKind("agent"), BaselineSHA: "base-sha", PromptHash: "h",
		Session: store.RunSession{StartNew: true},
	})
	if err != nil {
		t.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	if session == "" {
		t.Errorf("InsertSessionRunSkeleton() session = %q, want a session id", session)
	}
	if err := m.RecordPrompt(ctx, id, "do it"); err != nil {
		t.Fatalf("RecordPrompt: %v", err)
	}
	if err := m.RecordSpawn(ctx, store.Spawn{RunID: id, Pgid: 4242, StartedAt: at}); err != nil {
		t.Fatalf("RecordSpawn: %v", err)
	}

	pending, err := m.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		t.Fatalf("PendingRunsAwaitingDisposition: %v", err)
	}
	if len(pending) != 1 || pending[0].ID != int64(id) {
		t.Fatalf("PendingRunsAwaitingDisposition() = %v, want run %d", pending, id)
	}

	err = m.RecordDisposition(ctx, store.Disposition{
		RunID: id, Outcome: derive.OutcomePush, ExitCode: option.Some(0), Cost: option.None[float64](),
		EndedAt: at.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("RecordDisposition: %v", err)
	}
	pending, err = m.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		t.Fatalf("PendingRunsAwaitingDisposition after disposition: %v", err)
	}
	if len(pending) != 0 {
		t.Errorf("PendingRunsAwaitingDisposition() = %v after disposition, want none", pending)
	}

	if got, err := m.RunBaseline(ctx, id); err != nil || got != "base-sha" {
		t.Errorf("RunBaseline() = %q, %v, want base-sha", got, err)
	}
	if _, err := m.PassRuns(ctx); err != nil {
		t.Errorf("PassRuns: %v", err)
	}

	push := store.Push{Ticket: "sandbox://CC-1", Tip: "tip", BaseSHA: "base", BaseBranch: "main", At: at}
	if err := m.RecordPush(ctx, push); err != nil {
		t.Errorf("RecordPush: %v", err)
	}
	conflict := reconcile.RefreshConflict{
		Ticket: "sandbox://CC-1", Detail: "conflicted", Paths: []store.ConflictPath{{Path: "a.go"}},
	}
	if err := m.RecordRefreshConflict(ctx, conflict); err != nil {
		t.Errorf("RecordRefreshConflict: %v", err)
	}
}

func TestModule_LastError(t *testing.T) {
	t.Parallel()
	m, st := open(t)

	none, err := m.LastError(t.Context())
	if err != nil {
		t.Fatalf("LastError: %v", err)
	}
	if none.IsSome() {
		t.Errorf("LastError() = %v before any failure, want none", none)
	}

	if err := st.RecordTickError(t.Context(), store.TickError{At: at, Message: "boom"}); err != nil {
		t.Fatalf("RecordTickError: %v", err)
	}
	want, err := st.LastError(t.Context())
	if err != nil {
		t.Fatalf("st.LastError: %v", err)
	}
	got, err := m.LastError(t.Context())
	if err != nil {
		t.Fatalf("m.LastError: %v", err)
	}
	if diff := cmp.Diff(want, got, exportAll); diff != "" {
		t.Errorf("LastError mismatch (-want +got):\n%s", diff)
	}
	if !got.IsSome() {
		t.Errorf("LastError() = none after RecordTickError, want some")
	}
}

func TestModule_LastObservation(t *testing.T) {
	t.Parallel()
	m, st := open(t)

	_, found, err := m.LastObservation(t.Context())
	if err != nil {
		t.Fatalf("LastObservation: %v", err)
	}
	if found {
		t.Errorf("LastObservation() found = true before any save, want false")
	}

	if err := st.SaveObservation(t.Context(), derive.Observation{}); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	want, wantFound, err := st.LastObservation(t.Context())
	if err != nil {
		t.Fatalf("st.LastObservation: %v", err)
	}
	got, gotFound, err := m.LastObservation(t.Context())
	if err != nil {
		t.Fatalf("m.LastObservation: %v", err)
	}
	if gotFound != wantFound || !wantFound {
		t.Errorf("LastObservation() found = %v, want %v (true)", gotFound, wantFound)
	}
	if diff := cmp.Diff(want, got, exportAll); diff != "" {
		t.Errorf("LastObservation mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_LastImportError(t *testing.T) {
	t.Parallel()
	m, st := open(t)

	if _, found, err := m.LastImportError(t.Context()); err != nil || found {
		t.Fatalf("LastImportError() = found %v, err %v before any refusal, want none", found, err)
	}

	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	if err := st.RecordImportRefusal(t.Context(), "feat-a", "sandbox://CC-1", "conflict", at); err != nil {
		t.Fatalf("RecordImportRefusal: %v", err)
	}
	got, found, err := m.LastImportError(t.Context())
	if err != nil || !found {
		t.Fatalf("LastImportError() = found %v, err %v after a refusal, want found", found, err)
	}
	want := reconcile.ImportError{At: at, Feature: "feat-a", Message: "conflict"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("LastImportError mismatch (-want +got):\n%s", diff)
	}
}

func TestModule_Absorb(t *testing.T) {
	t.Parallel()
	t.Run("saves the observation", func(t *testing.T) {
		t.Parallel()
		m, _ := open(t)
		obs := derive.Observation{RepoErrors: map[string]string{"repo": "boom"}}
		if err := m.Absorb(t.Context(), reconcile.Absorption{Observation: option.Some(obs)}); err != nil {
			t.Fatalf("Absorb: %v", err)
		}
		got, found, err := m.LastObservation(t.Context())
		if err != nil || !found {
			t.Fatalf("LastObservation = %v, %v, want found", found, err)
		}
		if diff := cmp.Diff(obs.RepoErrors, got.RepoErrors); diff != "" {
			t.Errorf("RepoErrors mismatch (-want +got):\n%s", diff)
		}
	})
	t.Run("writes nothing when empty", func(t *testing.T) {
		t.Parallel()
		m, _ := open(t)
		if err := m.Absorb(t.Context(), reconcile.Absorption{}); err != nil {
			t.Fatalf("Absorb: %v", err)
		}
		if _, found, _ := m.LastObservation(t.Context()); found {
			t.Errorf("LastObservation found = true after an empty Absorb, want false")
		}
	})
}

func TestModule_RecordTickError(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	if err := m.RecordTickError(t.Context(), at, "boom"); err != nil {
		t.Fatalf("RecordTickError: %v", err)
	}
	last, err := m.LastError(t.Context())
	if err != nil {
		t.Fatalf("LastError: %v", err)
	}
	if !last.IsSome() || last.Unwrap().Message != "boom" || !last.Unwrap().At.Equal(at) {
		t.Errorf("LastError() = %v, want boom at %v", last, at)
	}
	if got := len(reconciletest.Events(t, st, store.EventTickError)); got != 1 {
		t.Errorf("tick error events = %d, want 1", got)
	}
}

func TestModule_AppendEvent(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	ev := store.Event{At: at, TicketURL: "sandbox://CC-1", Kind: store.EventParked, Detail: "stuck"}
	if err := m.AppendEvent(t.Context(), ev); err != nil {
		t.Fatalf("AppendEvent: %v", err)
	}
	if got := len(reconciletest.Events(t, st, store.EventParked)); got != 1 {
		t.Errorf("parked events = %d, want 1", got)
	}
}

func TestModule_PruneHistory(t *testing.T) {
	t.Parallel()
	m, _ := open(t)
	if err := m.PruneHistory(t.Context(), at); err != nil {
		t.Fatalf("PruneHistory: %v", err)
	}
}
