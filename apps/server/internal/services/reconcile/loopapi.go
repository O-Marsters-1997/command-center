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
	Workflow     = workflow.Workflow
	Step         = workflow.Step
	StepRun      = workflow.StepRun
	StepEvidence = workflow.StepEvidence
	ResolveBrief = workflow.ResolveBrief

	PathPolicy = delivery.Policy

	RunSession = store.RunSession
)

const (
	EffortHigh          = workflow.EffortHigh
	ResolveCommitPrefix = workflow.ResolveCommitPrefix

	ProtectedLabel = delivery.ProtectedLabel

	EventPushRefused           = store.EventPushRefused
	EventPushFailed            = store.EventPushFailed
	EventRemoveWorktreeRefused = store.EventRemoveWorktreeRefused
	EventVerdictTransition     = store.EventVerdictTransition
	EventRefreshRefused        = store.EventRefreshRefused
	EventRefreshed             = store.EventRefreshed
	EventRestacked             = store.EventRestacked
	EventRetargeted            = store.EventRetargeted
	EventRetargetFailed        = store.EventRetargetFailed
	EventCutFailed             = store.EventCutFailed
	EventSpawnFailed           = store.EventSpawnFailed
	EventWorktreeRemoved       = store.EventWorktreeRemoved
	EventLaunchCancelled       = store.EventLaunchCancelled
	EventMergeAborted          = store.EventMergeAborted
	EventMergeAbortFailed      = store.EventMergeAbortFailed
	EventFollowUpRefused       = store.EventFollowUpRefused
	EventDraftReady            = store.EventDraftReady
	EventDraftReadyFailed      = store.EventDraftReadyFailed
	EventResolveStarted        = store.EventResolveStarted
	EventResolveRefused        = store.EventResolveRefused
	EventRaiseRefused          = store.EventRaiseRefused
	EventCILogUnavailable      = store.EventCILogUnavailable
	EventParked                = store.EventParked
	EventStageEntered          = store.EventStageEntered
)

var (
	ErrArmedDependent = store.ErrArmedDependent

	Compose                 = workflow.Compose
	ComposeBase             = workflow.ComposeBase
	ComposeStep             = workflow.ComposeStep
	ComposeResolve          = workflow.ComposeResolve
	ComposeFixVerify        = workflow.ComposeFixVerify
	ComposeCILog            = workflow.ComposeCILog
	ComposeCILogUnavailable = workflow.ComposeCILogUnavailable
	ComposeAsking           = workflow.ComposeAsking

	DeniedPaths      = delivery.Denied
	ProtectedPaths   = delivery.Protected
	ProtectedSection = delivery.ProtectedSection
)

func (m *Module) PushedTips(ctx context.Context) (map[derive.TicketURL]derive.SHA, error) {
	tips, err := m.deps.Store.LastPushedTips(ctx)
	if err != nil {
		return nil, fmt.Errorf("read pushed tips: %w", err)
	}
	return tips, nil
}
