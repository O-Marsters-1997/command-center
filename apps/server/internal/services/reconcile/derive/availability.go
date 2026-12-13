package derive

import (
	"fmt"
	"slices"
	"strconv"
)

type Availability struct {
	Verb      Verb
	Available bool
	Why       string
	Risk      []RiskItem
}

type RiskItem struct{ Label, Value string }

var menuVerbs = []Verb{
	VerbReRun, VerbRetryPush, VerbRefresh, VerbResolve, VerbAbort, VerbCancel,
	VerbRaise, VerbAdoptHead, VerbKill, VerbRemoveWorktree, VerbTakeOver, VerbHandBack,
}

func Availabilities(t Ticket, s Snapshot) []Availability {
	e, ok := s.Entry(t.URL)
	if !ok {
		return nil
	}
	offered := s.OfferedVerbs(e)
	out := make([]Availability, len(menuVerbs))
	for i, verb := range menuVerbs {
		a := Availability{Verb: verb, Available: slices.Contains(offered, verb)}
		if !a.Available {
			a.Why = unavailableWhy(verb, e.State, s.obs.PRs[t.Ref()].Number)
		}
		a.Risk = s.risk(t, verb)
		out[i] = a
	}
	return out
}

func unavailableWhy(verb Verb, state State, prNumber int) string {
	switch {
	case verb == VerbRaise && prNumber > 0:
		return fmt.Sprintf("PR #%d exists", prNumber)
	case verb == VerbKill:
		return "no live agent run"
	}
	return fmt.Sprintf("not offered while %s", state.Label())
}

func (s Snapshot) risk(t Ticket, verb Verb) []RiskItem {
	var risk []RiskItem
	if verb == VerbKill {
		if pgid, ok := s.runs[t.URL].Pgid.Get(); ok {
			risk = append(risk, RiskItem{Label: "pgid", Value: strconv.Itoa(pgid)})
		}
	}
	if verb == VerbKill || verb == VerbRemoveWorktree {
		if path := s.obs.Worktrees[t.Ref()]; path != "" {
			risk = append(risk, RiskItem{Label: "worktree", Value: path})
		}
	}
	return risk
}
