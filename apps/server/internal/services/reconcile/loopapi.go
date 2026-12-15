package reconcile

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type (
	Workflow     = workflow.Workflow
	WorkflowRef  = workflow.Ref
	Step         = workflow.Step
	StepRun      = workflow.StepRun
	Input        = workflow.Input
	StepEvidence = workflow.StepEvidence
	ResolveBrief = workflow.ResolveBrief

	PathPolicy = delivery.Policy

	RunSession = store.RunSession

	WorktreeRemovedPayload       = store.WorktreeRemovedPayload
	RemoveWorktreeRefusedPayload = store.RemoveWorktreeRefusedPayload
	StepQueuedPayload            = store.StepQueuedPayload
	FactoryDonePayload           = store.FactoryDonePayload
	FactoryParkedPayload         = store.FactoryParkedPayload
	InputReceivedPayload         = store.InputReceivedPayload

	Verdict = workflow.Verdict
)

const (
	VerdictPassed  = workflow.VerdictPassed
	VerdictFailed  = workflow.VerdictFailed
	VerdictSkipped = workflow.VerdictSkipped
)

const (
	InputNone = workflow.InputNone
	NextDone  = workflow.NextDone
	NextPark  = workflow.NextPark
)

const (
	CommandNone   = workflow.CommandNone
	CommandVerify = workflow.CommandVerify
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
	EventStateEntered          = store.EventStateEntered
	EventStepQueued            = store.EventStepQueued
	EventFactoryDone           = store.EventFactoryDone
	EventFactoryParked         = store.EventFactoryParked
	EventInputReceived         = store.EventInputReceived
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
