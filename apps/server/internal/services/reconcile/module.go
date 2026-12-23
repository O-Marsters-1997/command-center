package reconcile

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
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
	PlanRun         = store.PlanRun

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
	usage     Spender
	base      derive.Daemon
	workflows WorkflowSource
}

type WorkflowSource interface {
	Workflows(ctx context.Context) (map[string]workflow.Workflow, error)
	Planners(ctx context.Context) (map[string]workflow.Workflow, error)
	Revisions(ctx context.Context, refs []workflow.Ref) (map[workflow.Ref]workflow.Workflow, error)
	Resolve(ctx context.Context, subjects []factory.Subject) ([]factory.Resolution, error)
}

type staticWorkflows map[string]workflow.Workflow

func StaticWorkflows(ws map[string]workflow.Workflow) WorkflowSource { return staticWorkflows(ws) }

func (s staticWorkflows) Workflows(context.Context) (map[string]workflow.Workflow, error) {
	return s.holding(func(w workflow.Workflow) []workflow.Step { return w.Steps }), nil
}

func (s staticWorkflows) Planners(context.Context) (map[string]workflow.Workflow, error) {
	return s.holding(func(w workflow.Workflow) []workflow.Step { return w.Planner }), nil
}

func (s staticWorkflows) holding(steps func(workflow.Workflow) []workflow.Step) map[string]workflow.Workflow {
	out := maps.Clone(s)
	maps.DeleteFunc(out, func(_ string, w workflow.Workflow) bool { return len(steps(w)) == 0 })
	return out
}

func (s staticWorkflows) Revisions(_ context.Context, refs []workflow.Ref) (map[workflow.Ref]workflow.Workflow, error) {
	out := make(map[workflow.Ref]workflow.Workflow, len(refs))
	for _, w := range s {
		out[w.Ref] = w
	}
	return out, nil
}

func (s staticWorkflows) Resolve(_ context.Context, subjects []factory.Subject) ([]factory.Resolution, error) {
	out := make([]factory.Resolution, len(subjects))
	for i, subject := range subjects {
		var err error
		heads := s.holding(func(w workflow.Workflow) []workflow.Step { return w.Steps })
		if out[i], err = factory.Resolve(nil, heads, subject); err != nil {
			return nil, fmt.Errorf("resolve builtin workflow: %w", err)
		}
	}
	return out, nil
}

func New(st *store.Store, spender Spender, cfg config.Config, workflows WorkflowSource) *Module {
	return &Module{
		Store:     st,
		usage:     spender,
		workflows: workflows,
		base: derive.Daemon{
			MaxAgents: cfg.MaxAgents, MaxCommands: cfg.MaxCommands, SpendLimit5h: cfg.SpendLimit5h,
		},
	}
}

func (m *Module) CurrentWorkflows(ctx context.Context) ([]workflow.Ref, error) {
	ws, err := m.workflows.Workflows(ctx)
	if err != nil {
		return nil, fmt.Errorf("read current workflows: %w", err)
	}
	refs := make([]workflow.Ref, 0, len(ws))
	for _, w := range ws {
		refs = append(refs, w.Ref)
	}
	slices.SortFunc(refs, func(a, b workflow.Ref) int { return strings.Compare(a.Name, b.Name) })
	return refs, nil
}

func (m *Module) ResolveWorkflow(ctx context.Context, subject factory.Subject) (workflow.Workflow, error) {
	resolved, err := m.workflows.Resolve(ctx, []factory.Subject{subject})
	if err != nil {
		return workflow.Workflow{}, fmt.Errorf("resolve workflow binding: %w", err)
	}
	ref := resolved[0].Workflow
	ws, err := m.workflows.Revisions(ctx, []workflow.Ref{ref})
	if err != nil {
		return workflow.Workflow{}, fmt.Errorf("read workflow %s r%d: %w", ref.Name, ref.Revision, err)
	}
	w, ok := ws[ref]
	if !ok {
		return workflow.Workflow{}, fmt.Errorf("workflow %s r%d: %w", ref.Name, ref.Revision, ErrUnknownWorkflow)
	}
	return w, nil
}

func (m *Module) WorkflowRevisions(
	ctx context.Context, refs []workflow.Ref,
) (map[workflow.Ref]workflow.Workflow, error) {
	ws, err := m.workflows.Revisions(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("read workflow revisions: %w", err)
	}
	return ws, nil
}

func (m *Module) CurrentWorkflow(ctx context.Context, name string) (workflow.Workflow, error) {
	ws, err := m.workflows.Workflows(ctx)
	if err != nil {
		return workflow.Workflow{}, fmt.Errorf("read current workflows: %w", err)
	}
	w, ok := ws[name]
	if !ok {
		return workflow.Workflow{}, fmt.Errorf("workflow %q: %w", name, ErrUnknownWorkflow)
	}
	return w, nil
}

func pinnedRefs(in derive.Input) []workflow.Ref {
	seen := map[workflow.Ref]bool{}
	for _, t := range in.Memberships {
		seen[t.Workflow] = true
	}
	for _, r := range in.Runs {
		seen[r.Workflow] = true
	}
	for _, p := range in.Pending {
		seen[p.Workflow] = true
	}
	delete(seen, workflow.Ref{})
	return slices.Collect(maps.Keys(seen))
}

func (m *Module) ConfigDaemon() derive.Daemon { return m.base }

func ApplyOwner(base derive.Daemon, owner settings.Owner) derive.Daemon {
	base.MaxAgents = owner.MaxAgents.UnwrapOr(base.MaxAgents)
	base.MaxCommands = owner.MaxCommands.UnwrapOr(base.MaxCommands)
	base.SpendLimit5h = owner.SpendLimit5h.UnwrapOr(base.SpendLimit5h)
	return base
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
	if in.Workflows, err = m.workflows.Revisions(ctx, pinnedRefs(in)); err != nil {
		return derive.Input{}, fmt.Errorf("load pinned workflows: %w", err)
	}
	in.FiveHour = spent.Readings[spend.FiveHour].Utilization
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
	owner, err := m.OwnerSettings(ctx)
	if err != nil {
		return Frame{}, fmt.Errorf("load owner settings: %w", err)
	}
	f := FrameOf(in, ApplyOwner(m.base, owner))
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
