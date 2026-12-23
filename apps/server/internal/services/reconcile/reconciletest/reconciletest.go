package reconciletest

import (
	"fmt"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

func Tickets(tb testing.TB, st *store.Store, tickets ...store.Ticket) {
	tb.Helper()
	if err := st.UpsertTickets(tb.Context(), tickets); err != nil {
		tb.Fatalf("UpsertTickets: %v", err)
	}
	if err := st.SaveObservation(tb.Context(), derive.Observation{}); err != nil {
		tb.Fatalf("SaveObservation: %v", err)
	}
}

func FeatureTicket(tb testing.TB, st *store.Store, url, repo, feature string) {
	tb.Helper()
	Tickets(tb, st, store.Ticket{URL: url, Repo: repo, Branch: "branch-" + url, Feature: feature})
}

func Disposed(tb testing.TB, st *store.Store, url string, kind derive.RunKind, endedAt time.Time, costUSD float64) {
	tb.Helper()
	Run(tb, st, RunOpts{
		TicketURL: url, Kind: kind, BaselineSHA: "deadbeef", PromptHash: "hash-" + url,
		Outcome: option.Some(derive.OutcomePush), Cost: option.Some(costUSD), EndedAt: endedAt,
	})
}

func Merged(tb testing.TB, st *store.Store, url string, at time.Time) {
	tb.Helper()
	if err := st.AppendEvent(tb.Context(), store.Event{At: at, TicketURL: url, Kind: store.EventPRMerged}); err != nil {
		tb.Fatalf("AppendEvent %s: %v", store.EventPRMerged, err)
	}
}

func FirstLaunch(tb testing.TB, st *store.Store, url string, at time.Time) (launchID int64) {
	tb.Helper()
	req := store.LaunchRequest{Ticket: url, PromptHash: "h", Workflow: DefaultRef, At: at}
	if err := st.QueueLaunch(tb.Context(), req); err != nil {
		tb.Fatalf("QueueLaunch: %v", err)
	}
	if err := st.ApplyLaunches(tb.Context(), at); err != nil {
		tb.Fatalf("ApplyLaunches: %v", err)
	}
	return 1
}

func Verb(tb testing.TB, st *store.Store, v store.VerbRequest) int64 {
	tb.Helper()
	id, err := st.Queue(tb.Context(), v)
	if err != nil {
		tb.Fatalf("QueueVerbIntent(%s, %s): %v", v.Ticket, v.Verb, err)
	}
	return id
}

func Events(tb testing.TB, st *store.Store, kind store.EventKind) []store.Event {
	tb.Helper()
	all, err := st.Events(tb.Context())
	if err != nil {
		tb.Fatalf("Events: %v", err)
	}
	if kind == "" {
		return all
	}
	var selected []store.Event
	for _, e := range all {
		if e.Kind == kind {
			selected = append(selected, e)
		}
	}
	return selected
}

type PushedOpts struct {
	URL, Tip, Base, BaseTip string
	At                      time.Time
}

func Pushed(tb testing.TB, st *store.Store, o PushedOpts) {
	tb.Helper()
	if err := st.RecordPush(tb.Context(), store.Push{
		Ticket: derive.TicketURL(o.URL), Tip: derive.SHA(o.Tip), BaseBranch: o.Base,
		BaseSHA: derive.SHA(o.BaseTip), At: o.At,
	}); err != nil {
		tb.Fatalf("RecordPush: %v", err)
	}
}

type RunOpts struct {
	TicketURL string
	Kind      derive.RunKind
	Session   store.RunSession
	Pgid      int
	StartedAt time.Time
	LogPath   string
	Outcome   option.Option[derive.Outcome]
	EndedAt   time.Time
	ExitCode  option.Option[int]
	Cost      option.Option[float64]

	PromptHash  string
	BaselineSHA string
	Step        workflow.StepName
	Workflow    workflow.Ref
	LaunchID    int64
	Cause       workflow.Cause

	Alive      bool
	ObservedAt time.Time
}

var DefaultRef = workflow.Ref{Name: config.DefaultWorkflow, Revision: 1}

func Run(tb testing.TB, st *store.Store, o RunOpts) (runID int64) {
	tb.Helper()
	ref := o.Workflow
	if ref == (workflow.Ref{}) {
		ref = DefaultRef
	}
	id, _, err := st.InsertSessionRunSkeleton(tb.Context(), store.RunSkeleton{
		Ticket: o.TicketURL, Kind: o.Kind, Session: o.Session, PromptHash: o.PromptHash,
		BaselineSHA: o.BaselineSHA, Step: o.Step, Workflow: ref, LaunchID: o.LaunchID,
		Cause: o.Cause,
	})
	if err != nil {
		tb.Fatalf("InsertSessionRunSkeleton: %v", err)
	}
	runID = int64(id)
	if !o.StartedAt.IsZero() {
		if err := st.RecordSpawn(tb.Context(), store.Spawn{
			RunID: derive.RunID(runID), Pgid: o.Pgid, StartedAt: o.StartedAt, LogPath: o.LogPath,
		}); err != nil {
			tb.Fatalf("RecordSpawn: %v", err)
		}
	}
	if o.Outcome.IsSome() {
		if err := st.RecordDisposition(tb.Context(), store.Disposition{
			RunID: derive.RunID(runID), Outcome: o.Outcome.Unwrap(), ExitCode: o.ExitCode, Cost: o.Cost, EndedAt: o.EndedAt,
		}); err != nil {
			tb.Fatalf("RecordDisposition: %v", err)
		}
	}
	if o.Alive {
		obs := derive.Observation{
			ObservedAt: o.ObservedAt,
			Runs:       map[derive.TicketURL]derive.RunObservation{derive.TicketURL(o.TicketURL): {Alive: true}},
		}
		if err := st.SaveObservation(tb.Context(), obs); err != nil {
			tb.Fatalf("SaveObservation: %v", err)
		}
	}
	return runID
}

func BuiltinSource() reconcile.WorkflowSource {
	ws, err := factory.Builtin()
	if err != nil {
		panic(fmt.Sprintf("factory.Builtin: %v", err))
	}
	return reconcile.StaticWorkflows(ws)
}

func Workflows(tb testing.TB) map[string]workflow.Workflow {
	tb.Helper()
	ws, err := factory.Builtin()
	if err != nil {
		tb.Fatalf("factory.Builtin: %v", err)
	}
	return ws
}
