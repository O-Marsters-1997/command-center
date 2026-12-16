package store

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type Disposition struct {
	RunID       derive.RunID
	Outcome     derive.Outcome
	ExitCode    option.Option[int]
	Cost        option.Option[float64]
	LastMessage option.Option[string]
	Metrics     option.Option[agentlog.RunMetrics]
	EndedAt     time.Time
	Commits     int
	Skipped     bool
	Verdict     option.Option[workflow.Verdict]
}

type Push struct {
	Ticket     derive.TicketURL
	Tip        derive.SHA
	BaseSHA    derive.SHA
	BaseBranch string
	At         time.Time
	Protected  []delivery.PathMatch
}

type RunSkeleton struct {
	Ticket      string
	Kind        derive.RunKind
	BaselineSHA string
	PromptHash  string
	Choice      workflow.AgentChoice
	Session     RunSession
	Cause       derive.FollowUpCause

	Step     workflow.StepName
	Workflow workflow.Ref
	Input    workflow.Input
	LaunchID int64
	Round    int
}

type Spawn struct {
	RunID     derive.RunID
	Pgid      int
	StartedAt time.Time
	LogPath   string
}

type LaunchRequest struct {
	Ticket     string
	PromptHash string
	Group      string
	Context    string
	Choice     workflow.AgentChoice
	Workflow   string
	At         time.Time
}

type VerbRequest struct {
	Ticket   string
	Verb     derive.Verb
	Payload  string
	At       time.Time
	QueuedBy derive.QueuedBy

	HoldUntil time.Time
}

type Consumption struct {
	At          time.Time
	Outcome     derive.IntentOutcome
	Detail      string
	Run         option.Option[derive.RunID]
	TicketState derive.State
}

type FollowUpPayload struct {
	Message  string                 `json:"message"`
	Model    string                 `json:"model"`
	Effort   workflow.Effort        `json:"effort,omitempty"`
	Comments []derive.ReviewComment `json:"comments,omitempty"`
}

func (p FollowUpPayload) Encode() (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("encode follow-up payload: %w", err)
	}
	return string(raw), nil
}

func DecodeFollowUpPayload(raw string) FollowUpPayload {
	var p FollowUpPayload
	if strings.HasPrefix(raw, "{") && json.Unmarshal([]byte(raw), &p) == nil {
		return p
	}
	return FollowUpPayload{Message: raw}
}

type EditRequest struct {
	Ticket    string
	Branch    string
	BlockedBy []string
	At        time.Time
}
