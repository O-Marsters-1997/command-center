package derive

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

const MaxAutoRounds = 2

type FollowUpCause string

const (
	CauseNone         FollowUpCause = ""
	CauseCIFailed     FollowUpCause = "ci_failed"
	CauseVerifyFailed FollowUpCause = "verify_failed"
)

func AllFollowUpCauses() []FollowUpCause { return []FollowUpCause{CauseCIFailed, CauseVerifyFailed} }

type AutoHistory struct {
	Rounds  int
	LastTip SHA
}

type Feedback struct {
	Ticket TicketURL
	Kind   workflow.InputKind
	Key    string
	Cause  FollowUpCause
	Red    []workflow.RedCheck
}

func (s Snapshot) Feedback() []Feedback {
	var out []Feedback
	for _, e := range s.Entries {
		if len(s.intents[e.Ticket.URL]) > 0 {
			continue
		}
		if f, ok := s.feedbackFor(e); ok {
			out = append(out, f)
		}
	}
	return out
}

func (s Snapshot) feedbackFor(e Entry) (Feedback, bool) {
	switch e.State {
	case RefreshConflicted:
		at, ok := s.Conflict(e.Ticket.URL).Get()
		key := fmt.Sprintf("conflict %s %s", at.BranchTip, at.BaseTip)
		return Feedback{Ticket: e.Ticket.URL, Kind: workflow.InputConflict, Key: key}, ok
	case CIFailed:
		push, ok := e.LastPush.Get()
		red := e.RedChecks(s.obs.PRs[e.Ticket.Ref()].Checks)
		if !ok || len(red) == 0 || s.auto[e.Ticket.URL].Rounds >= MaxAutoRounds {
			return Feedback{}, false
		}
		return Feedback{
			Ticket: e.Ticket.URL, Kind: workflow.InputCILog, Key: "ci " + string(push.PushedTip),
			Cause: CauseCIFailed, Red: red,
		}, true
	}
	return Feedback{}, false
}

func parkExhausted(state State, reason Reason, history AutoHistory) (State, Reason) {
	if (state != CIFailed && state != VerificationFailed) || history.Rounds < MaxAutoRounds {
		return state, reason
	}
	return Parked, Reason(fmt.Sprintf("still failing after %d automatic follow-ups: %s", history.Rounds, reason))
}

func (s Snapshot) AutoRemovals() []TicketURL {
	var out []TicketURL
	for _, e := range s.Entries {
		_, present := s.obs.Worktrees[e.Ticket.Ref()]
		_, refused := s.refusals[e.Ticket.URL]
		queued := len(s.intents[e.Ticket.URL]) + len(s.held[e.Ticket.URL])
		settled := e.State == PRMerged || e.State == IssueClosed || e.State == Withdrawn
		if !settled || !present || refused || queued > 0 {
			continue
		}
		out = append(out, e.Ticket.URL)
	}
	return out
}

func (s Snapshot) Undoable(url TicketURL) bool {
	e, ok := s.Entry(url)
	return ok && e.State != PRMerged
}
