package derive

import "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"

type (
	GlyphWord  = workflow.GlyphWord
	Outcome    = workflow.Outcome
	Reason     = workflow.Reason
	Ticket     = workflow.Ticket
	ConflictAt = workflow.ConflictAt
)

const (
	GlyphUnknown   = workflow.GlyphUnknown
	GlyphFailed    = workflow.GlyphFailed
	GlyphAttention = workflow.GlyphAttention
	GlyphRunning   = workflow.GlyphRunning
	GlyphPending   = workflow.GlyphPending
	GlyphChecking  = workflow.GlyphChecking
	GlyphReady     = workflow.GlyphReady
	GlyphBlocked   = workflow.GlyphBlocked
	GlyphDone      = workflow.GlyphDone

	OutcomeUnknown   = workflow.OutcomeUnknown
	OutcomePush      = workflow.OutcomePush
	OutcomeFailed    = workflow.OutcomeFailed
	OutcomeCutFailed = workflow.OutcomeCutFailed
	OutcomeAsked     = workflow.OutcomeAsked
	OutcomeContinued = workflow.OutcomeContinued
	OutcomePassed    = workflow.OutcomePassed

	MissingDependencyMarker = workflow.MissingDependencyMarker
)
