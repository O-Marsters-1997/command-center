package derive

import (
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type Wave struct {
	N       int
	Tickets []TicketURL
	Waits   []TicketURL // unmerged tickets of earlier waves that gate it
}

func Waves(feature string, s Snapshot) []Wave {
	blocking := make(map[TicketURL][]TicketURL)
	merged := make(map[TicketURL]bool)
	var members []TicketURL
	for _, e := range s.Entries {
		if e.Ticket.Feature != feature {
			continue
		}
		members = append(members, e.Ticket.URL)
		blocking[e.Ticket.URL] = e.Ticket.BlockedBy
		merged[e.Ticket.URL] = e.State == PRMerged
	}
	number := WaveNumbers(blocking)
	var waves []Wave
	for _, url := range members {
		n := number[url]
		for len(waves) < n {
			waves = append(waves, Wave{N: len(waves) + 1})
		}
		w := &waves[n-1]
		w.Tickets = append(w.Tickets, url)
		for _, blocker := range blocking[url] {
			if _, in := blocking[blocker]; in && !merged[blocker] && !slices.Contains(w.Waits, blocker) {
				w.Waits = append(w.Waits, blocker)
			}
		}
	}
	return waves
}

type LaunchCandidate struct {
	URL               TicketURL
	Unlock            Unlock
	Authorised        bool
	PromptHashMatches bool
	HasRun            bool
	ConflictedBase    string
	Next              workflow.Next
	InFlight          bool
	RedBlocker        TicketURL
}

func (c LaunchCandidate) eligible() bool {
	if c.InFlight {
		return true
	}
	return c.Unlock.Unlocked && c.Authorised && c.PromptHashMatches && !c.HasRun &&
		c.ConflictedBase == "" && c.RedBlocker == ""
}

func (c LaunchCandidate) command() bool {
	step, ok := c.Next.Step.Get()
	return c.Next.Kind == workflow.NextRun && ok && step.Command
}

func LaunchPlan(candidates []LaunchCandidate, load Load, caps Caps, spendPaused bool) []TicketURL {
	if spendPaused {
		return nil
	}

	var selected []TicketURL
	for _, inFlight := range []bool{true, false} {
		for _, c := range candidates {
			if c.InFlight != inFlight || !c.eligible() || !load.fits(c.command(), caps) {
				continue
			}
			selected = append(selected, c.URL)
			load = load.charge(c.command())
		}
	}
	return selected
}
