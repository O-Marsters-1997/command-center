package derive

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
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

type AutoFollowUp struct {
	Ticket  TicketURL
	Cause   FollowUpCause
	Tip     SHA
	LogPath string
}

func (s Snapshot) AutoFollowUps() []AutoFollowUp {
	var out []AutoFollowUp
	for _, e := range s.Entries {
		auto, ok := s.autoCandidate(e)
		if !ok {
			continue
		}
		history := s.auto[e.Ticket.URL]
		if history.Rounds >= MaxAutoRounds || history.LastTip == auto.Tip || len(s.intents[e.Ticket.URL]) > 0 {
			continue
		}
		out = append(out, auto)
	}
	return out
}

func (s Snapshot) autoCandidate(e Entry) (AutoFollowUp, bool) {
	if e.State == VerificationFailed {
		fact, ok := s.verifyFacts[e.Ticket.URL]
		return AutoFollowUp{Ticket: e.Ticket.URL, Cause: CauseVerifyFailed, Tip: fact.Tip, LogPath: fact.LogPath}, ok
	}
	push, ok := e.LastPush.Get()
	if e.State != CIFailed || !ok {
		return AutoFollowUp{}, false
	}
	checks := s.obs.PRs[e.Ticket.Ref()].Checks
	red := e.RedChecks(checks)
	if len(red) == 0 || slices.ContainsFunc(red, func(c workflow.RedCheck) bool { return checks[c.Name].Attempt <= 1 }) {
		return AutoFollowUp{}, false
	}
	return AutoFollowUp{Ticket: e.Ticket.URL, Cause: CauseCIFailed, Tip: push.PushedTip}, true
}

func parkExhausted(state State, reason Reason, history AutoHistory) (State, Reason) {
	if (state != CIFailed && state != VerificationFailed) || history.Rounds < MaxAutoRounds {
		return state, reason
	}
	return Parked, Reason(fmt.Sprintf("still failing after %d automatic follow-ups: %s", history.Rounds, reason))
}

const RemovalRetryAfter = 10 * time.Minute

func (s Snapshot) AutoRemovals() []TicketURL {
	var out []TicketURL
	for _, e := range s.Entries {
		_, present := s.obs.Worktrees[e.Ticket.Ref()]
		refusal, refused := s.refusals[e.Ticket.URL]
		backingOff := refused && s.now.Sub(refusal.At) < RemovalRetryAfter
		queued := len(s.intents[e.Ticket.URL]) + len(s.held[e.Ticket.URL])
		settled := e.State == PRMerged || e.State == IssueClosed || e.State == Withdrawn
		if !settled || !present || backingOff || queued > 0 {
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

type Rerun struct {
	Ticket     TicketURL
	DetailsURL string
}

func (s Snapshot) Reruns() []Rerun {
	var out []Rerun
	for _, e := range s.Entries {
		pr := s.obs.PRs[e.Ticket.Ref()]
		if pr.State != Open {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(pr.Checks)) {
			c := pr.Checks[name]
			if c.Attempt == 1 && ToVerdictCheckState(c) == verdict.Failure {
				out = append(out, Rerun{Ticket: e.Ticket.URL, DetailsURL: c.DetailsURL})
			}
		}
	}
	return out
}
