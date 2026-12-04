package reconcile

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

type (
	Ticket       = store.Ticket
	TickError    = store.TickError
	VerbRequest  = store.VerbRequest
	Consumption  = store.Consumption
	Spawn        = store.Spawn
	Disposition  = store.Disposition
	Push         = store.Push
	Event        = store.Event
	ConflictPath = store.ConflictPath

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

type RefreshConflict struct {
	Ticket derive.TicketURL
	Detail string
	Paths  []ConflictPath
}

var ErrNotImplemented = errors.New("reconcile: not implemented")

type Spender interface {
	Spend(ctx context.Context, now time.Time) (usage.Spend, error)
}

type Deps struct {
	Store     Store
	Usage     Spender
	Workflows map[string]workflow.Workflow
}

type Module struct {
	deps   Deps
	daemon derive.Daemon
	closer io.Closer
}

func Build(deps Deps) *Module {
	workflows := deps.Workflows
	if workflows == nil {
		workflows = Workflows(config.Workflows())
	}
	return &Module{deps: deps, daemon: derive.Daemon{Workflows: workflows}}
}

func (m *Module) WithConfig(cfg config.Config) *Module {
	m.daemon.MaxAgents, m.daemon.MaxVerifies, m.daemon.SpendLimit5h = cfg.MaxAgents, cfg.MaxVerifies, cfg.SpendLimit5h
	return m
}

func New(st *store.Store, spender Spender, workflows map[string]workflow.Workflow) *Module {
	return Build(Deps{Store: st, Usage: spender, Workflows: workflows})
}

func Open(dsn string, spender Spender, workflows map[string]workflow.Workflow) (*Module, error) {
	st, err := store.OpenStore(dsn)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	m := New(st, spender, workflows)
	m.closer = st
	return m, nil
}

func (m *Module) Close() error {
	if m.closer == nil {
		return nil
	}
	if err := m.closer.Close(); err != nil {
		return fmt.Errorf("close store: %w", err)
	}
	return nil
}

func (m *Module) Routes(mux *http.ServeMux) {}

func (m *Module) Load(ctx context.Context) (derive.Input, error) {
	in, err := m.deps.Store.PlanInput(ctx)
	if err != nil {
		return derive.Input{}, fmt.Errorf("load plan input: %w", err)
	}
	spent, err := m.deps.Usage.Spend(ctx, in.Obs.ObservedAt)
	if err != nil {
		return derive.Input{}, fmt.Errorf("load five-hour spend: %w", err)
	}
	in.FiveHour = spent.Readings[agentlog.FiveHour].Utilization
	return in, nil
}

func (m *Module) Frame(ctx context.Context, now time.Time, obs, prev derive.Observation) (Frame, error) {
	in, err := m.Load(ctx)
	if err != nil {
		return Frame{}, err
	}
	in.Now, in.Obs, in.Prev = now, obs, prev
	in.Intents, in.Held = splitHeld(in.Intents, now)
	return FrameOf(in, m.daemon), nil
}

type Frame struct {
	Input    derive.Input
	Snapshot derive.Snapshot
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

func (m *Module) Queue(ctx context.Context, r VerbRequest) (int64, error) {
	id, err := m.deps.Store.QueueVerbIntent(ctx, r)
	if err != nil {
		return 0, fmt.Errorf("queue intent: %w", err)
	}
	return id, nil
}

func (m *Module) PendingIntents(ctx context.Context, verb derive.Verb) ([]derive.Intent, error) {
	rows, err := m.deps.Store.PendingVerbIntents(ctx, verb)
	if err != nil {
		return nil, fmt.Errorf("read pending intents: %w", err)
	}
	intents := make([]derive.Intent, len(rows))
	for i, row := range rows {
		intents[i] = derive.Intent{
			ID: row.ID, Ticket: derive.TicketURL(row.TicketID), Verb: verb, Payload: row.Payload, HoldUntil: row.HoldUntil,
		}
	}
	return intents, nil
}

func (m *Module) Tickets(ctx context.Context) ([]Ticket, error) {
	tickets, err := m.deps.Store.Tickets(ctx)
	if err != nil {
		return nil, fmt.Errorf("read tickets: %w", err)
	}
	return tickets, nil
}

func (m *Module) LatestRunsByTicket(ctx context.Context) (map[derive.TicketURL]derive.RunSummary, error) {
	runs, err := m.deps.Store.LatestRunsByTicket(ctx)
	if err != nil {
		return nil, fmt.Errorf("read latest runs: %w", err)
	}
	return runs, nil
}

func (m *Module) LastError(ctx context.Context) (option.Option[TickError], error) {
	last, err := m.deps.Store.LastError(ctx)
	if err != nil {
		return option.None[TickError](), fmt.Errorf("read last error: %w", err)
	}
	return last, nil
}

func (m *Module) LastObservation(ctx context.Context) (derive.Observation, bool, error) {
	obs, found, err := m.deps.Store.LastObservation(ctx)
	if err != nil {
		return derive.Observation{}, false, fmt.Errorf("read last observation: %w", err)
	}
	return obs, found, nil
}

func (m *Module) LastImportError(ctx context.Context) (ImportError, bool, error) {
	e, found, err := m.deps.Store.LastImportError(ctx)
	if err != nil {
		return ImportError{}, false, fmt.Errorf("read last import error: %w", err)
	}
	return e, found, nil
}

func (m *Module) RunDetails(ctx context.Context, id derive.RunID) (RunDetails, error) {
	d, err := m.deps.Store.RunDetails(ctx, id)
	if err != nil {
		return RunDetails{}, fmt.Errorf("read run details: %w", err)
	}
	return d, nil
}

func (m *Module) SessionRunsForTicket(ctx context.Context, ticketID string) ([]SessionRun, error) {
	runs, err := m.deps.Store.SessionRunsForTicket(ctx, ticketID)
	if err != nil {
		return nil, fmt.Errorf("read session runs: %w", err)
	}
	return runs, nil
}

func (m *Module) IntentHistory(ctx context.Context, since time.Time) ([]derive.IntentRecord, error) {
	records, err := m.deps.Store.IntentHistory(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("read intent history: %w", err)
	}
	return records, nil
}

func (m *Module) Activities(ctx context.Context) ([]Activity, error) {
	activities, err := m.deps.Store.Activities(ctx)
	if err != nil {
		return nil, fmt.Errorf("read activities: %w", err)
	}
	return activities, nil
}

func (m *Module) MergedWithdrawnTicket(ctx context.Context, url string) (Ticket, error) {
	t, err := m.deps.Store.MergedWithdrawnTicket(ctx, url)
	if err != nil {
		return Ticket{}, fmt.Errorf("read merged withdrawn ticket: %w", err)
	}
	return t, nil
}

func (m *Module) BoardTicketSpend(ctx context.Context, repo, feature string) (map[string]BoardTicketSpend, error) {
	spend, err := m.deps.Store.BoardTicketSpend(ctx, repo, feature)
	if err != nil {
		return nil, fmt.Errorf("read board ticket spend: %w", err)
	}
	return spend, nil
}

func (m *Module) QueueLaunch(ctx context.Context, l LaunchRequest) error {
	if err := m.deps.Store.QueueLaunchIntent(ctx, l); err != nil {
		return fmt.Errorf("queue launch intent: %w", err)
	}
	return nil
}

func (m *Module) QueueEditTicket(ctx context.Context, e EditRequest) error {
	if err := m.deps.Store.QueueEditTicketIntent(ctx, e); err != nil {
		return fmt.Errorf("queue edit ticket intent: %w", err)
	}
	return nil
}

func (m *Module) QueueTrack(ctx context.Context, repo, seedPath string, at time.Time) (bool, error) {
	queued, err := m.deps.Store.QueueTrackIntent(ctx, repo, seedPath, at)
	if err != nil {
		return false, fmt.Errorf("queue track intent: %w", err)
	}
	return queued, nil
}

func (m *Module) Events(ctx context.Context) ([]Event, error) {
	events, err := m.deps.Store.Events(ctx)
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}
	return events, nil
}

func (m *Module) WithdrawHeld(ctx context.Context, id int64, now time.Time) error {
	if err := m.deps.Store.WithdrawHeldIntent(ctx, id, now); err != nil {
		return fmt.Errorf("withdraw held intent: %w", err)
	}
	return nil
}

func (m *Module) IntentConsumed(ctx context.Context, id int64) (bool, error) {
	consumed, err := m.deps.Store.IntentConsumed(ctx, id)
	if err != nil {
		return false, fmt.Errorf("read intent consumed: %w", err)
	}
	return consumed, nil
}

func (m *Module) LatestRunLog(ctx context.Context, ticket string) (path string, ended bool, err error) {
	path, ended, err = m.deps.Store.LatestRunLog(ctx, ticket)
	if err != nil {
		return "", false, fmt.Errorf("read latest run log: %w", err)
	}
	return path, ended, nil
}

func (m *Module) Raise(ctx context.Context, ticket derive.TicketURL, tip derive.SHA, at time.Time) (int64, error) {
	id, err := m.deps.Store.Raise(ctx, ticket, tip, at)
	if err != nil {
		return 0, fmt.Errorf("raise: %w", err)
	}
	return id, nil
}

func (m *Module) RequestChanges(
	ctx context.Context, ticket derive.TicketURL, payload FollowUpPayload, at time.Time,
) error {
	if err := m.deps.Store.RequestChanges(ctx, ticket, payload, at); err != nil {
		return fmt.Errorf("request changes: %w", err)
	}
	return nil
}

func (m *Module) Consume(ctx context.Context, id int64, c Consumption) error {
	if err := m.deps.Store.ConsumeVerbIntent(ctx, id, c); err != nil {
		return fmt.Errorf("consume intent %d: %w", id, err)
	}
	return nil
}

func (m *Module) Absorb(ctx context.Context, a Absorption) error {
	st := m.deps.Store
	if len(a.Checking) > 0 {
		if err := st.IncrementCheckingTicks(ctx, a.Checking); err != nil {
			return fmt.Errorf("increment checking ticks: %w", err)
		}
	}
	for _, url := range a.ResetChecking {
		if err := st.ResetCheckingTicks(ctx, url); err != nil {
			return fmt.Errorf("reset checking ticks for %s: %w", url, err)
		}
	}
	for _, url := range a.Disarm {
		if err := st.DisarmTicket(ctx, string(url)); err != nil {
			return fmt.Errorf("%w", err)
		}
	}
	if a.Verdicts != nil {
		if err := st.SaveLastVerdicts(ctx, a.Verdicts); err != nil {
			return fmt.Errorf("save last verdicts: %w", err)
		}
	}
	if a.Observation.IsSome() {
		if err := st.SaveObservation(ctx, a.Observation.Unwrap()); err != nil {
			return fmt.Errorf("save observation: %w", err)
		}
	}
	return nil
}

func (m *Module) ImportTickets(
	ctx context.Context, feature, repo string, tickets []ImportedTicket, now time.Time,
) error {
	if err := m.deps.Store.ImportRepoTickets(ctx, feature, repo, tickets, now); err != nil {
		return fmt.Errorf("write imported tickets: %w", err)
	}
	return nil
}

func (m *Module) RecordImportRefusal(ctx context.Context, feature, ticketURL, message string, now time.Time) error {
	if err := m.deps.Store.RecordImportRefusal(ctx, feature, ticketURL, message, now); err != nil {
		return fmt.Errorf("record import refusal: %w", err)
	}
	return nil
}

func (m *Module) RecordSpawn(ctx context.Context, s Spawn) error {
	if err := m.deps.Store.RecordSpawn(ctx, s); err != nil {
		return fmt.Errorf("record spawn: %w", err)
	}
	return nil
}

func (m *Module) RecordDisposition(ctx context.Context, d Disposition) error {
	if err := m.deps.Store.RecordDisposition(ctx, d); err != nil {
		return fmt.Errorf("record disposition: %w", err)
	}
	return nil
}

func (m *Module) RecordPush(ctx context.Context, p Push) error {
	if err := m.deps.Store.RecordPush(ctx, p); err != nil {
		return fmt.Errorf("record push: %w", err)
	}
	return nil
}

func (m *Module) RecordRefreshConflict(ctx context.Context, c RefreshConflict) error {
	if err := m.deps.Store.RecordRefreshConflict(ctx, string(c.Ticket), c.Detail, c.Paths); err != nil {
		return fmt.Errorf("record refresh conflict: %w", err)
	}
	return nil
}

func (m *Module) ApplyLaunches(ctx context.Context, now time.Time) error {
	if err := m.deps.Store.ApplyLaunchIntents(ctx, now); err != nil {
		return fmt.Errorf("apply launch intents: %w", err)
	}
	return nil
}

func (m *Module) Withdraw(
	ctx context.Context, ticket derive.TicketURL, now time.Time, merged bool,
) ([]derive.RunID, error) {
	runs, err := m.deps.Store.WithdrawTicket(ctx, string(ticket), now, merged)
	if err != nil {
		return nil, fmt.Errorf("withdraw %s: %w", ticket, err)
	}
	return runs, nil
}

func (m *Module) AppendEvent(ctx context.Context, e Event) error {
	if err := m.deps.Store.AppendEvent(ctx, e); err != nil {
		return fmt.Errorf("append event: %w", err)
	}
	return nil
}

func (m *Module) RecordTickError(ctx context.Context, at time.Time, msg string) error {
	if err := m.deps.Store.RecordTickError(ctx, TickError{At: at, Message: msg}); err != nil {
		return fmt.Errorf("record tick error: %w", err)
	}
	return nil
}

func (m *Module) PruneHistory(ctx context.Context, now time.Time) error {
	if err := m.deps.Store.PruneHistory(ctx, now); err != nil {
		return fmt.Errorf("prune history: %w", err)
	}
	return nil
}

func (m *Module) RunBaseline(ctx context.Context, id derive.RunID) (string, error) {
	sha, err := m.deps.Store.RunBaseline(ctx, id)
	if err != nil {
		return "", fmt.Errorf("read run baseline: %w", err)
	}
	return sha, nil
}

func (m *Module) PassRuns(ctx context.Context) (map[derive.TicketURL][]workflow.StepRun, error) {
	passes, err := m.deps.Store.PassRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("read pass runs: %w", err)
	}
	return passes, nil
}
