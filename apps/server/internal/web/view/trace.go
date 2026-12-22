package view

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type Trace struct {
	Ticket   string       `json:"ticket"`
	Launch   int64        `json:"launch_id"`
	Workflow string       `json:"workflow"`
	Revision int          `json:"revision"`
	Entries  []TraceEntry `json:"entries"`
}

type TraceEntry struct {
	At       string   `json:"at"`
	Kind     string   `json:"kind"`
	RunID    *int64   `json:"run_id,omitempty"`
	Step     string   `json:"step,omitempty"`
	Round    int      `json:"round,omitempty"`
	Input    string   `json:"input,omitempty"`
	InputKey string   `json:"input_key,omitempty"`
	Verdict  string   `json:"verdict,omitempty"`
	Duration *string  `json:"duration,omitempty"`
	Spend    *float64 `json:"spend,omitempty"`
	Detail   string   `json:"detail,omitempty"`
	Cause    string   `json:"cause"`
}

func (r *Reader) Trace(ctx context.Context, now time.Time, ref string) (Trace, error) {
	_, _, url, err := r.awaitTicket(ctx, now, ref, 0)
	if err != nil {
		return Trace{}, err
	}
	return r.loadTrace(ctx, string(url))
}

func (r *Reader) loadTrace(ctx context.Context, ticketURL string) (Trace, error) {
	runs, err := r.reconcile.TraceRuns(ctx, ticketURL)
	if err != nil {
		return Trace{}, fmt.Errorf("load trace runs: %w", err)
	}
	var events []reconcile.Event
	err = r.reconcile.EachTicketEvent(ctx, ticketURL, 0, func(e reconcile.Event) error {
		events = append(events, e)
		return nil
	})
	if err != nil {
		return Trace{}, fmt.Errorf("load ticket events: %w", err)
	}
	return buildTrace(ticketURL, runs, events), nil
}

type stamped struct {
	at    time.Time
	entry TraceEntry
}

func buildTrace(ticket string, runs []reconcile.TraceRun, events []reconcile.Event) Trace {
	t := Trace{Ticket: ticket, Entries: []TraceEntry{}}
	if len(runs) > 0 {
		last := runs[len(runs)-1]
		t.Launch, t.Workflow, t.Revision = last.LaunchID, last.Workflow, last.Revision
		runs = slices.DeleteFunc(slices.Clone(runs), func(r reconcile.TraceRun) bool { return r.LaunchID != t.Launch })
	}
	used := make([]bool, len(runs))
	var items []stamped
	lastInput := -1
	for _, e := range events {
		entry := TraceEntry{At: stamp(e.At), Kind: string(e.Kind), Detail: e.Detail}
		switch e.Kind {
		case reconcile.EventStepQueued:
			var p reconcile.StepQueuedPayload
			if json.Unmarshal([]byte(e.Detail), &p) != nil {
				continue
			}
			entry.Step, entry.Round, entry.InputKey = p.Step, p.Round, p.InputKey
			entry.Detail = fmt.Sprintf("%s r%d", p.Workflow, p.Revision)
			entry.Cause = causeLabel(p.Cause)
			i := slices.IndexFunc(runs, func(r reconcile.TraceRun) bool { return r.Step == p.Step && r.Round == p.Round })
			for j := i; j >= 0 && j < len(runs); j++ {
				if !used[j] && runs[j].Step == p.Step && runs[j].Round == p.Round {
					used[j] = true
					entry.Cause = ""
					if lastInput >= 0 {
						items[lastInput].entry.RunID = &runs[j].ID
					}
					break
				}
			}
			lastInput = -1
		case reconcile.EventInputReceived:
			var p reconcile.InputReceivedPayload
			if json.Unmarshal([]byte(e.Detail), &p) != nil {
				continue
			}
			entry.Input, entry.InputKey, entry.Detail = p.Kind, p.Key, ""
			lastInput = len(items)
		case reconcile.EventFactoryDone:
			var p reconcile.FactoryDonePayload
			if json.Unmarshal([]byte(e.Detail), &p) != nil {
				continue
			}
			entry.Detail = fmt.Sprintf("%s r%d", p.Workflow, p.Revision)
			if p.PRFromStep {
				entry.Detail += ", PR from step"
			}
		case reconcile.EventFactoryParked:
			var p reconcile.FactoryParkedPayload
			if json.Unmarshal([]byte(e.Detail), &p) != nil {
				continue
			}
			entry.Detail = p.Reason
		case reconcile.EventPushed, reconcile.EventPROpened:
		case reconcile.EventPRMerged:
			entry.Kind = "settled"
		case reconcile.EventUnknown, reconcile.EventPushRefused, reconcile.EventPushFailed,
			reconcile.EventImportRefused, reconcile.EventRemoveWorktreeRefused, reconcile.EventVerdictTransition,
			reconcile.EventTickError, reconcile.EventRefreshRefused, reconcile.EventRefreshConflicted,
			reconcile.EventRefreshed, reconcile.EventRestacked,
			reconcile.EventRetargeted, reconcile.EventRetargetFailed, reconcile.EventChecksLanded,
			reconcile.EventRunLaunched, reconcile.EventRunDisposed, reconcile.EventCutFailed,
			reconcile.EventSpawnFailed, reconcile.EventWorktreeRemoved, reconcile.EventLaunchCancelled,
			reconcile.EventMergeAborted, reconcile.EventMergeAbortFailed, reconcile.EventFollowUpRefused,
			reconcile.EventDraftReady, reconcile.EventDraftReadyFailed, reconcile.EventLaunch,
			reconcile.EventResolveStarted, reconcile.EventResolveRefused, reconcile.EventRaiseRefused,
			reconcile.EventCILogUnavailable, reconcile.EventParked, reconcile.EventStageEntered,
			reconcile.EventStateEntered:
			continue
		default:
			continue
		}
		items = append(items, stamped{at: e.At, entry: entry})
	}
	for _, r := range runs {
		entry := TraceEntry{
			At: stamp(r.Started), Kind: "run", RunID: new(r.ID), Step: r.Step, Round: r.Round, Verdict: r.Verdict,
			Cause: causeLabel(r.Cause),
		}
		if ended, ok := r.Ended.Get(); ok {
			entry.Duration = new(ended.Sub(r.Started).Round(time.Second).String())
		}
		if cost, ok := r.Cost.Get(); ok {
			entry.Spend = &cost
		}
		items = append(items, stamped{at: r.Started, entry: entry})
	}
	slices.SortStableFunc(items, func(a, b stamped) int { return cmp.Compare(a.at.UnixNano(), b.at.UnixNano()) })
	for _, it := range items {
		t.Entries = append(t.Entries, it.entry)
	}
	return t
}

func causeLabel(c reconcile.Cause) string {
	switch c.Kind {
	case workflow.CauseStart:
		return "start"
	case workflow.CauseRound:
		return fmt.Sprintf("fix round: %s %s", c.Step, c.Verdict)
	case workflow.CauseStale:
		return "stale verdict"
	case workflow.CauseInput:
		return strings.TrimSpace("input " + string(c.Input))
	}
	return "cause not recorded"
}

func stamp(at time.Time) string { return at.UTC().Format(time.RFC3339) }

func timeline(entries []TraceEntry, week spend.Factor) []TimelineEntry {
	out := make([]TimelineEntry, len(entries))
	for i, e := range entries {
		te := TimelineEntry{
			At: e.At, Kind: e.Kind, Step: e.Step, Round: e.Round, Input: e.Input, Verdict: e.Verdict, Detail: e.Detail,
			Cause: e.Cause,
		}
		if e.RunID != nil {
			te.RunID = *e.RunID
		}
		if e.Duration != nil {
			te.Duration = *e.Duration
		}
		if e.Spend != nil {
			te.Spend = option.Some(viewkit.SpendOf(*e.Spend, week))
		}
		out[i] = te
	}
	return out
}
