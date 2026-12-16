package reconcile

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type (
	Activity         = store.Activity
	RunDetails       = store.RunDetails
	SessionRun       = store.SessionRun
	TraceRun         = store.TraceRun
	TicketRun        = store.TicketRun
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
	Settlement       = store.Settlement
	SettledTicket    = store.SettledTicket
	SettledQuery     = store.SettledQuery
	SettledPage      = store.SettledPage
	SettledOutcome   = store.SettledOutcome

	Plan        = store.Plan
	PlanFile    = workflow.PlanFile
	PlanState   = workflow.PlanState
	Effort      = workflow.Effort
	AgentChoice = workflow.AgentChoice
	StepName    = workflow.StepName
	RedCheck    = workflow.RedCheck

	PathMatch      = delivery.PathMatch
	DeliveryPolicy = delivery.Policy
)

const (
	PlanProposed  = workflow.PlanProposed
	PlanApproved  = workflow.PlanApproved
	PlanFiled     = workflow.PlanFiled
	PlanDiscarded = workflow.PlanDiscarded

	RunIDPlaceholder = workflow.RunIDPlaceholder
	TickPeriod       = store.TickPeriod
)

var (
	ErrIntentTooLate = store.ErrIntentTooLate
	ErrNoPlan        = store.ErrNoPlan
	ErrPlanState     = store.ErrPlanState
	ParseEffort      = workflow.ParseEffort
	AllEfforts       = workflow.AllEfforts
	ClassifyPaths    = delivery.Classify

	DecodeFollowUpPayload = store.DecodeFollowUpPayload
	Unreachable           = store.Unreachable
	OpenStore             = store.OpenStore
)

const (
	EventPROpened     = store.EventPROpened
	EventPRMerged     = store.EventPRMerged
	EventChecksLanded = store.EventChecksLanded
	EventRunLaunched  = store.EventRunLaunched
	EventPushed       = store.EventPushed
	EventRunDisposed  = store.EventRunDisposed

	SettledMerged = store.SettledMerged
	SettledClosed = store.SettledClosed
)

var ErrNotFound = store.ErrNotFound

const eventPageSize = 500

func (m *Module) EachTicketEvent(ctx context.Context, ticket string, afterID int64, fn func(Event) error) error {
	for {
		page, err := m.TicketEventsAfter(ctx, ticket, afterID, eventPageSize)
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
