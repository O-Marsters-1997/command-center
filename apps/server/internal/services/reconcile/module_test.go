package reconcile_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/usagetest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

var exportAll = cmp.Exporter(func(reflect.Type) bool { return true })

var at = time.Date(2026, 9, 28, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) (*reconcile.Module, *store.Store) {
	t.Helper()
	st := cctest.Store(t)
	workflows := reconcile.StaticWorkflows(reconciletest.Workflows(t))
	return reconcile.New(st, usage.New(cctest.Pool(st), nil), config.Config{}, workflows), st
}

func TestModule_Load(t *testing.T) {
	t.Parallel()
	m, st := open(t)
	reconciletest.FeatureTicket(t, st, "sandbox://CC-1", "cc-sandbox", "feat-a")
	reconciletest.Disposed(t, st, "sandbox://CC-1", derive.RunKind("agent"), at, 2)

	usagetest.Readings(t, cctest.Pool(st),
		spend.Reading{Window: spend.FiveHour, Utilization: 0.10, ResetsAt: at.Add(time.Hour), At: at.Add(-time.Hour)},
		spend.Reading{Window: spend.FiveHour, Utilization: 0.42, ResetsAt: at.Add(2 * time.Hour), At: at},
		spend.Reading{Window: spend.SevenDay, Utilization: 0.19, ResetsAt: at.Add(24 * time.Hour), At: at},
	)

	want, err := st.PlanInput(t.Context())
	if err != nil {
		t.Fatalf("PlanInput: %v", err)
	}
	want.FiveHour = 0.42
	want.Workflows = map[reconcile.WorkflowRef]reconcile.Workflow{}
	for _, w := range reconciletest.Workflows(t) {
		want.Workflows[w.Ref] = w
	}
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
		limitedStore := cctest.Store(t)
		limited := reconcile.New(
			limitedStore, usage.New(cctest.Pool(limitedStore), nil), config.Config{MaxAgents: 1, MaxCommands: 1},
			reconcile.StaticWorkflows(reconciletest.Workflows(t)),
		)
		f, err := limited.Frame(t.Context(), at, derive.Observation{}, derive.Observation{})
		if err != nil {
			t.Fatalf("Frame: %v", err)
		}
		want := reconcile.FrameOf(f.Input, derive.Daemon{
			MaxAgents: 1, MaxCommands: 1,
		})
		want.Settled = []store.SettledTicket{}
		if diff := cmp.Diff(want, f, exportAll); diff != "" {
			t.Errorf("Frame() under max_agents 1 mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("an owner override takes effect on the next frame and NULL leaves config", func(t *testing.T) {
		t.Parallel()
		st := cctest.Store(t)
		cfg := config.Config{MaxAgents: 1, MaxCommands: 2}
		m := reconcile.New(st, usage.New(cctest.Pool(st), nil), cfg, reconciletest.BuiltinSource())
		frame := func() reconcile.Frame {
			f, err := m.Frame(t.Context(), at, derive.Observation{}, derive.Observation{})
			if err != nil {
				t.Fatalf("Frame: %v", err)
			}
			return f
		}
		wantFor := func(agents, commands int) reconcile.Frame {
			f := frame()
			want := reconcile.FrameOf(f.Input, derive.Daemon{
				MaxAgents: agents, MaxCommands: commands,
			})
			want.Settled = f.Settled
			return want
		}

		if diff := cmp.Diff(wantFor(1, 2), frame(), exportAll); diff != "" {
			t.Errorf("Frame() with no override mismatch (-want +got):\n%s", diff)
		}
		owner := settings.Owner{MaxAgents: option.Some(4)}
		if err := st.SaveOwnerSettings(t.Context(), owner, at); err != nil {
			t.Fatalf("SaveOwnerSettings: %v", err)
		}
		if diff := cmp.Diff(wantFor(4, 2), frame(), exportAll); diff != "" {
			t.Errorf("Frame() with max_agents 4 mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("loads only tickets settled in the last seven days", func(t *testing.T) {
		t.Parallel()
		m, st := open(t)
		for url, settledAt := range map[string]time.Time{
			"sandbox://CC-2": at.Add(-time.Hour), "sandbox://CC-3": at.Add(-8 * 24 * time.Hour),
		} {
			reconciletest.FeatureTicket(t, st, url, "cc-sandbox", "feat-a")
			merged := store.Settlement{Outcome: store.SettledMerged}
			if err := st.Withdraw(t.Context(), derive.TicketURL(url), settledAt, merged); err != nil {
				t.Fatalf("Withdraw(%s): %v", url, err)
			}
		}

		f, err := m.Frame(t.Context(), at, derive.Observation{}, derive.Observation{})
		if err != nil {
			t.Fatalf("Frame: %v", err)
		}
		var got []string
		for _, s := range f.Settled {
			got = append(got, s.URL)
		}
		if diff := cmp.Diff([]string{"sandbox://CC-2"}, got); diff != "" {
			t.Errorf("Frame().Settled urls mismatch (-want +got):\n%s", diff)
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

func TestModule_LaunchPause(t *testing.T) {
	t.Parallel()
	m, _ := open(t)

	paused := func(now time.Time) option.Option[derive.Pause] {
		f, err := m.Frame(t.Context(), now, derive.Observation{}, derive.Observation{})
		if err != nil {
			t.Fatalf("Frame: %v", err)
		}
		return f.Snapshot.Pause()
	}

	if got := paused(at); got.IsSome() {
		t.Fatalf("Pause() before any pause = %v, want none", got)
	}
	if err := m.SetLaunchPause(t.Context(), true, at); err != nil {
		t.Fatalf("SetLaunchPause(true): %v", err)
	}
	got, ok := paused(at.Add(time.Hour)).Get()
	if !ok || got.Cause != derive.PauseOwner || !got.Since.Equal(at) {
		t.Errorf("Pause() after pausing = %v, %v, want owner since %v", got, ok, at)
	}
	if err := m.SetLaunchPause(t.Context(), false, at); err != nil {
		t.Fatalf("SetLaunchPause(false): %v", err)
	}
	if got := paused(at); got.IsSome() {
		t.Errorf("Pause() after resuming = %v, want none", got)
	}
}
