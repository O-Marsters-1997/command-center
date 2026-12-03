package reconcile

import (
	"context"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type (
	Activity         = store.Activity
	RunDetails       = store.RunDetails
	SessionRun       = store.SessionRun
	BoardTicketSpend = store.BoardTicketSpend
	PendingRun       = store.PendingRun
	RunSkeleton      = store.RunSkeleton
	LaunchRequest    = store.LaunchRequest
	EditRequest      = store.EditRequest
	EditTicketIntent = store.EditTicketIntent
	FollowUpPayload  = store.FollowUpPayload
	EventKind        = store.EventKind
	CheckState       = derive.CheckState
	ReviewComment    = derive.ReviewComment
	ImportError      = store.ImportError

	Effort         = workflow.Effort
	AgentChoice    = workflow.AgentChoice
	StepName       = workflow.StepName
	RedCheck       = workflow.RedCheck
	FollowUpPrompt = workflow.FollowUpPrompt

	PathMatch      = delivery.PathMatch
	DeliveryPolicy = delivery.Policy
)

const (
	RunIDPlaceholder = workflow.RunIDPlaceholder
	TickPeriod       = store.TickPeriod
)

var (
	ErrIntentTooLate = store.ErrIntentTooLate
	ParseEffort      = workflow.ParseEffort
	AllEfforts       = workflow.AllEfforts
	ComposeFixCI     = workflow.ComposeFixCI
	ClassifyPaths    = delivery.Classify

	DecodeFollowUpPayload = store.DecodeFollowUpPayload
	Unreachable           = store.Unreachable
)

const (
	EventPROpened     = store.EventPROpened
	EventPRMerged     = store.EventPRMerged
	EventChecksLanded = store.EventChecksLanded
	EventRunLaunched  = store.EventRunLaunched
	EventPushed       = store.EventPushed
	EventRunDisposed  = store.EventRunDisposed
)

var ErrNotFound = store.ErrNotFound

const eventPageSize = 500

func (m *Module) EachTicketEvent(ctx context.Context, ticket string, afterID int64, fn func(Event) error) error {
	for {
		page, err := m.deps.Store.TicketEventsAfter(ctx, ticket, afterID, eventPageSize)
		if err != nil {
			return fmt.Errorf("read ticket events for %s: %w", ticket, err)
		}
		for _, e := range page {
			if err := fn(e); err != nil {
				return err
			}
			afterID = e.ID
		}
		if len(page) < eventPageSize {
			return nil
		}
	}
}

func (m *Module) PendingEditTicketIntents(ctx context.Context) ([]EditTicketIntent, error) {
	intents, err := m.deps.Store.PendingEditTicketIntents(ctx)
	if err != nil {
		return nil, fmt.Errorf("read edit-ticket intents: %w", err)
	}
	return intents, nil
}

func (m *Module) EditTicket(ctx context.Context, ticket, branch string, blockedBy []string) error {
	if err := m.deps.Store.EditTicket(ctx, ticket, branch, blockedBy); err != nil {
		return fmt.Errorf("edit ticket: %w", err)
	}
	return nil
}

func (m *Module) TrackPending(ctx context.Context, repo string) (bool, error) {
	pending, err := m.deps.Store.TrackPending(ctx, repo)
	if err != nil {
		return false, fmt.Errorf("read track pending: %w", err)
	}
	return pending, nil
}

func (m *Module) FeatureFirstLaunch(ctx context.Context, feature string) (time.Time, error) {
	at, err := m.deps.Store.FeatureFirstLaunch(ctx, feature)
	if err != nil {
		return time.Time{}, fmt.Errorf("read feature first launch: %w", err)
	}
	return at, nil
}

func (m *Module) PendingRunsAwaitingDisposition(ctx context.Context) ([]PendingRun, error) {
	runs, err := m.deps.Store.PendingRunsAwaitingDisposition(ctx)
	if err != nil {
		return nil, fmt.Errorf("read pending runs: %w", err)
	}
	return runs, nil
}

func (m *Module) RecordPrompt(ctx context.Context, run derive.RunID, prompt string) error {
	if err := m.deps.Store.RecordPrompt(ctx, int64(run), prompt); err != nil {
		return fmt.Errorf("record prompt: %w", err)
	}
	return nil
}

func (m *Module) RecordQuestion(ctx context.Context, run derive.RunID, question string) error {
	if err := m.deps.Store.RecordQuestion(ctx, int64(run), question); err != nil {
		return fmt.Errorf("record question: %w", err)
	}
	return nil
}

func (m *Module) InsertSessionRunSkeleton(ctx context.Context, r RunSkeleton) (derive.RunID, string, error) {
	id, session, err := m.deps.Store.InsertSessionRunSkeleton(ctx, r)
	if err != nil {
		return 0, "", fmt.Errorf("insert run skeleton: %w", err)
	}
	return derive.RunID(id), session, nil
}

func (m *Module) InsertCutFailedRun(ctx context.Context, r RunSkeleton, at time.Time) (derive.RunID, error) {
	id, err := m.deps.Store.InsertCutFailedRun(ctx, r, at)
	if err != nil {
		return 0, fmt.Errorf("insert cut-failed run: %w", err)
	}
	return derive.RunID(id), nil
}
