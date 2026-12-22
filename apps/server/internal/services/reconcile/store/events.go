package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

type EventKind string

const (
	EventUnknown               EventKind = ""
	EventPushRefused           EventKind = "push_refused"
	EventPushFailed            EventKind = "push_failed"
	EventPushed                EventKind = "pushed"
	EventImportRefused         EventKind = "import_refused"
	EventRemoveWorktreeRefused EventKind = "remove_worktree_refused"
	EventVerdictTransition     EventKind = "verdict_transition"
	EventTickError             EventKind = "tick_error"
	EventRefreshRefused        EventKind = "refresh_refused"
	EventRefreshConflicted     EventKind = "refresh_conflicted"
	EventRefreshed             EventKind = "refreshed"
	EventRestacked             EventKind = "restacked"
	EventRetargeted            EventKind = "retargeted"
	EventRetargetFailed        EventKind = "retarget_failed"
	EventPROpened              EventKind = "pr_opened"
	EventPRMerged              EventKind = "pr_merged"
	EventChecksLanded          EventKind = "checks_landed"
	EventRunLaunched           EventKind = "run_launched"
	EventRunDisposed           EventKind = "run_disposed"
	EventCutFailed             EventKind = "cut_failed"
	EventSpawnFailed           EventKind = "spawn_failed"
	EventWorktreeRemoved       EventKind = "worktree_removed"
	EventLaunchCancelled       EventKind = "launch_cancelled"
	EventMergeAborted          EventKind = "merge_aborted"
	EventMergeAbortFailed      EventKind = "merge_abort_failed"
	EventFollowUpRefused       EventKind = "follow_up_refused"
	EventDraftReady            EventKind = "draft_ready"
	EventDraftReadyFailed      EventKind = "draft_ready_failed"
	EventLaunch                EventKind = "launch"
	EventResolveStarted        EventKind = "resolve_started"
	EventResolveRefused        EventKind = "resolve_refused"
	EventRaiseRefused          EventKind = "raise_refused"
	EventCILogUnavailable      EventKind = "ci_log_unavailable"
	EventParked                EventKind = "parked"
	EventStageEntered          EventKind = "stage_entered"
	EventStateEntered          EventKind = "state_entered"
	EventStepQueued            EventKind = "step_queued"
	EventFactoryDone           EventKind = "factory_done"
	EventFactoryParked         EventKind = "factory_parked"
	EventInputReceived         EventKind = "input_received"
)

var allEventKinds = []EventKind{
	EventPushRefused, EventPushFailed, EventPushed, EventImportRefused, EventRemoveWorktreeRefused,
	EventVerdictTransition, EventTickError, EventRefreshRefused, EventRefreshConflicted, EventRefreshed,
	EventRestacked, EventRetargeted, EventRetargetFailed, EventPROpened,
	EventPRMerged, EventChecksLanded, EventRunLaunched, EventRunDisposed, EventCutFailed,
	EventSpawnFailed, EventWorktreeRemoved, EventLaunchCancelled, EventMergeAborted,
	EventMergeAbortFailed, EventFollowUpRefused, EventDraftReady, EventDraftReadyFailed, EventLaunch,
	EventResolveStarted, EventResolveRefused, EventRaiseRefused, EventCILogUnavailable,
	EventParked, EventStageEntered, EventStateEntered, EventStepQueued, EventFactoryDone,
	EventFactoryParked, EventInputReceived,
}

type StepQueuedPayload struct {
	Workflow string         `json:"workflow"`
	Revision int            `json:"revision"`
	Step     string         `json:"step"`
	Round    int            `json:"round"`
	InputKey string         `json:"input_key,omitempty"`
	Cause    workflow.Cause `json:"cause,omitzero"`
}

type FactoryDonePayload struct {
	Workflow   string `json:"workflow"`
	Revision   int    `json:"revision"`
	PRFromStep bool   `json:"pr_from_step"`
}

type FactoryParkedPayload struct {
	Workflow string `json:"workflow"`
	Revision int    `json:"revision"`
	Reason   string `json:"reason"`
}

type InputReceivedPayload struct {
	Kind string `json:"kind"`
	Key  string `json:"key"`
}

func (p StepQueuedPayload) Encode() (string, error) {
	raw, err := encodeJSON("step queued payload", p)
	return string(raw), err
}

func (p FactoryDonePayload) Encode() (string, error) {
	raw, err := encodeJSON("factory done payload", p)
	return string(raw), err
}

func (p FactoryParkedPayload) Encode() (string, error) {
	raw, err := encodeJSON("factory parked payload", p)
	return string(raw), err
}

func (p InputReceivedPayload) Encode() (string, error) {
	raw, err := encodeJSON("input received payload", p)
	return string(raw), err
}

type WorktreeRemovedPayload struct {
	Proof string     `json:"proof"`
	Tip   kernel.SHA `json:"tip"`
}

type RemoveWorktreeRefusedPayload struct {
	Reason   string       `json:"reason"`
	Unpushed []kernel.SHA `json:"unpushed,omitempty"`
}

func (p WorktreeRemovedPayload) Encode() (string, error) {
	raw, err := encodeJSON("worktree removed payload", p)
	return string(raw), err
}

func (p RemoveWorktreeRefusedPayload) Encode() (string, error) {
	raw, err := encodeJSON("remove worktree refused payload", p)
	return string(raw), err
}

func decodeRefusalReason(detail string) string {
	var p RemoveWorktreeRefusedPayload
	if json.Unmarshal([]byte(detail), &p) != nil || p.Reason == "" {
		return detail
	}
	return p.Reason
}

type ConflictPath struct {
	Path      string
	Generated bool
}

type RefreshConflict struct {
	Ticket derive.TicketURL
	Detail string
	Paths  []ConflictPath
}

func (s *Store) RecordRefreshConflict(ctx context.Context, c RefreshConflict) error {
	ticket, detail := string(c.Ticket), c.Detail
	type row struct {
		Path      string `json:"path"`
		Generated bool   `json:"generated"`
	}
	rows := make([]row, len(c.Paths))
	for i, p := range c.Paths {
		rows[i] = row(p)
	}
	encoded, err := encodeJSON("conflict paths", rows)
	if err != nil {
		return fmt.Errorf("record %s for %s: %w", EventRefreshConflicted, ticket, err)
	}
	err = s.inTx(ctx, func(q *sqlc.Queries) error {
		id, err := q.AppendEventReturningID(ctx, sqlc.AppendEventReturningIDParams{
			TicketID: nullIfEmpty(ticket), Kind: string(EventRefreshConflicted), Detail: detail,
		})
		if err != nil {
			return fmt.Errorf("append event: %w", err)
		}
		if err := q.InsertConflictPaths(ctx, sqlc.InsertConflictPathsParams{EventID: id, Paths: encoded}); err != nil {
			return fmt.Errorf("insert conflict paths: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("record %s for %s: %w", EventRefreshConflicted, ticket, err)
	}
	return nil
}

func AllEventKinds() []EventKind { return slices.Clone(allEventKinds) }

func ParseEventKind(s string) (EventKind, error) {
	if k := EventKind(s); slices.Contains(allEventKinds, k) {
		return k, nil
	}
	return EventUnknown, fmt.Errorf("unknown event kind %q", s)
}
