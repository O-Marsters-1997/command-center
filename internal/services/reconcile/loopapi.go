package reconcile

import (
	"context"
	"fmt"

	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/internal/services/reconcile/workflow"
)

type (
	Workflow       = workflow.Workflow
	Step           = workflow.Step
	StepRun        = workflow.StepRun
	StepEvidence   = workflow.StepEvidence
	AgentChoice    = workflow.AgentChoice
	Effort         = workflow.Effort
	ResolveBrief   = workflow.ResolveBrief
	FollowUpPrompt = workflow.FollowUpPrompt

	PathMatch  = delivery.PathMatch
	PathPolicy = delivery.Policy

	RunSession = store.RunSession
)

const (
	EffortHigh          = workflow.EffortHigh
	RunIDPlaceholder    = workflow.RunIDPlaceholder
	ResolveCommitPrefix = workflow.ResolveCommitPrefix

	ProtectedLabel = delivery.ProtectedLabel

	TickPeriod = store.TickPeriod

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

	DecodeFollowUpPayload = store.DecodeFollowUpPayload

	Compose                 = workflow.Compose
	ComposeBase             = workflow.ComposeBase
	ComposeStep             = workflow.ComposeStep
	ComposeResolve          = workflow.ComposeResolve
	ComposeFixCI            = workflow.ComposeFixCI
	ComposeFixVerify        = workflow.ComposeFixVerify
	ComposeCILog            = workflow.ComposeCILog
	ComposeCILogUnavailable = workflow.ComposeCILogUnavailable
	ComposeAsking           = workflow.ComposeAsking

	ClassifyPaths    = delivery.Classify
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
