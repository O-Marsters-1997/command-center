package derive

import "github.com/O-Marsters-1997/command-center/internal/plan"

type (
	Input       = plan.Input
	Intent      = plan.Intent
	Verb        = plan.Verb
	TicketURL   = plan.TicketURL
	Observation = plan.Observation
	RunSummary  = plan.RunSummary
	RunID       = plan.RunID
	StepRun     = plan.StepRun
	Workflow    = plan.Workflow
	CheckState  = plan.CheckState

	SHA          = plan.SHA
	IntentRecord = plan.IntentRecord

	ReviewComment = plan.ReviewComment
	Side          = plan.Side
)

const (
	SideOld = plan.SideOld
	SideNew = plan.SideNew
)
