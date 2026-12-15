package reconcile

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

type (
	Ticket          = store.Ticket
	TickError       = store.TickError
	VerbRequest     = store.VerbRequest
	Consumption     = store.Consumption
	Spawn           = store.Spawn
	Disposition     = store.Disposition
	Push            = store.Push
	Event           = store.Event
	ConflictPath    = store.ConflictPath
	RefreshConflict = store.RefreshConflict

	ImportedTicket       = store.ImportedTicket
	FeatureConflictError = store.FeatureConflictError
	FeatureClosureError  = store.FeatureClosureError
)

type Absorption struct {
	Observation   option.Option[derive.Observation]
	Verdicts      map[string]string
	Checking      []derive.TicketURL
	ResetChecking []derive.TicketURL
	Disarm        []derive.TicketURL
}

var ErrNotImplemented = errors.New("reconcile: not implemented")

type Spender interface {
	Spend(ctx context.Context, now time.Time) (usage.Spend, error)
}

type Module struct {
	*store.Store
	usage  Spender
	daemon derive.Daemon
}

func New(st *store.Store, spender Spender, cfg config.Config, workflows map[string]workflow.Workflow) *Module {
	if workflows == nil {
		workflows, _ = factory.Builtin()
	}
	return &Module{
		Store: st,
		usage: spender,
		daemon: derive.Daemon{
			MaxAgents: cfg.MaxAgents, MaxVerifies: cfg.MaxVerifies, SpendLimit5h: cfg.SpendLimit5h, Workflows: workflows,
		},
	}
}

func (m *Module) HasWorkflow(name string) bool {
	_, ok := m.daemon.Workflows[name]
	return ok
}

func (m *Module) WorkflowNames() []string {
	return slices.Sorted(maps.Keys(m.daemon.Workflows))
}

func (m *Module) Load(ctx context.Context) (derive.Input, error) {
	in, err := m.PlanInput(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("load plan input: %w", err)
	}
	spent, err := m.usage.Spend(ctx, in.Obs.ObservedAt)
	if err != nil {
		return derive.Input{}, fmt.Errorf("load five-hour spend: %w", err)
	}
	in.FiveHour = spent.Readings[agentlog.FiveHour].Utilization
	if in.LaunchPaused, err = m.LaunchPause(ctx); err != nil {
		return derive.Input{}, fmt.Errorf("load launch pause: %w", err)
	}
	return in, nil
}

func (m *Module) Frame(ctx context.Context, now time.Time, obs, prev derive.Observation) (Frame, error) {
	in, err := m.Load(ctx)
	if err != nil {
		return Frame{}, err
	}
	in.Now, in.Obs, in.Prev = now, obs, prev
	in.Intents, in.Held = splitHeld(in.Intents, now)
	settled, err := m.SettledTickets(ctx, store.SettledQuery{
		Since: option.Some(now.Add(-recentSettledWindow)), Limit: recentSettledLimit,
	})
	if err != nil {
		return Frame{}, fmt.Errorf("load recent settled tickets: %w", err)
	}
	f := FrameOf(in, m.daemon)
	f.Settled = settled.Tickets
	return f, nil
}

const (
	recentSettledWindow = 7 * 24 * time.Hour
	recentSettledLimit  = 200
)

type Frame struct {
	Input    derive.Input
	Snapshot derive.Snapshot
	Settled  []store.SettledTicket
}

func FrameOf(in derive.Input, d derive.Daemon) Frame {
	return Frame{Input: in, Snapshot: d.Derive(in)}
}

func splitHeld(
	byTicket map[derive.TicketURL][]derive.Intent, now time.Time,
) (released, held map[derive.TicketURL][]derive.Intent) {
	released = make(map[derive.TicketURL][]derive.Intent, len(byTicket))
	held = make(map[derive.TicketURL][]derive.Intent)
	for url, intents := range byTicket {
		for _, i := range intents {
			if i.HeldAt(now) {
				held[url] = append(held[url], i)
			} else {
				released[url] = append(released[url], i)
			}
		}
	}
	return released, held
}

func (m *Module) Absorb(ctx context.Context, a Absorption) error {
	if len(a.Checking) > 0 {
		if err := m.IncrementCheckingTicks(ctx, a.Checking); err != nil {
			return fmt.Errorf("increment checking ticks: %w", err)
		}
	}
	for _, url := range a.ResetChecking {
		if err := m.ResetCheckingTicks(ctx, url); err != nil {
			return fmt.Errorf("reset checking ticks for %s: %w", url, err)
		}
	}
	for _, url := range a.Disarm {
		if err := m.DisarmTicket(ctx, string(url)); err != nil {
			return fmt.Errorf("disarm %s: %w", url, err)
		}
	}
	if a.Verdicts != nil {
		if err := m.SaveLastVerdicts(ctx, a.Verdicts); err != nil {
			return fmt.Errorf("save last verdicts: %w", err)
		}
	}
	if a.Observation.IsSome() {
		if err := m.SaveObservation(ctx, a.Observation.Unwrap()); err != nil {
			return fmt.Errorf("save observation: %w", err)
		}
	}
	return nil
}
