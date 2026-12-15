package derive

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type PreviewOutcome string

const (
	PreviewLaunch PreviewOutcome = "launch"
	PreviewArm    PreviewOutcome = "arm"
	PreviewRefuse PreviewOutcome = "refuse"
)

type PreviewPick struct {
	URL     TicketURL
	Outcome PreviewOutcome
	Refusal string
}

type LaunchPreview struct {
	Picks     []PreviewPick
	SlotsUsed Load
	Caps      Caps
	Then      []PreviewStep
}

type PreviewStep struct {
	When     TicketURL
	Launches []TicketURL
}

func (c LaunchCandidate) refusal() string {
	switch {
	case c.InFlight:
		return ""
	case c.HasRun:
		return "already has a run"
	case c.ConflictedBase != "":
		return string(conflictedBaseReason(c.ConflictedBase))
	case c.RedBlocker != "":
		return fmt.Sprintf("blocked by red %s", c.RedBlocker)
	}
	return ""
}

func Preview(picks []TicketURL, candidates []LaunchCandidate, load Load, caps Caps, paused bool) LaunchPreview {
	var distinct []TicketURL
	for _, url := range picks {
		if !slices.Contains(distinct, url) {
			distinct = append(distinct, url)
		}
	}
	picks = distinct
	byURL := make(map[TicketURL]LaunchCandidate, len(candidates))
	var picked []LaunchCandidate
	for _, c := range candidates {
		byURL[c.URL] = c
		if slices.Contains(picks, c.URL) {
			picked = append(picked, c)
		}
	}
	plan := LaunchPlan(picked, load, caps, paused)

	out := LaunchPreview{Caps: caps, SlotsUsed: load}
	var waits []TicketURL
	then := map[TicketURL][]TicketURL{}
	for _, url := range picks {
		c, ok := byURL[url]
		pick := PreviewPick{URL: url}
		switch {
		case !ok:
			pick.Outcome, pick.Refusal = PreviewRefuse, "unknown ticket"
		case slices.Contains(plan, url):
			pick.Outcome = PreviewLaunch
			out.SlotsUsed = out.SlotsUsed.charge(c.command())
		case c.refusal() != "":
			pick.Outcome, pick.Refusal = PreviewRefuse, c.refusal()
		default:
			pick.Outcome = PreviewArm
			for _, blocker := range c.Unlock.Blocking {
				if _, seen := then[blocker]; !seen {
					waits = append(waits, blocker)
				}
				then[blocker] = append(then[blocker], url)
			}
		}
		out.Picks = append(out.Picks, pick)
	}
	for _, blocker := range waits {
		out.Then = append(out.Then, PreviewStep{When: blocker, Launches: then[blocker]})
	}
	return out
}

func (s Snapshot) LaunchPreview(picks []TicketURL) LaunchPreview {
	candidates := slices.Clone(s.launch)
	for i, c := range candidates {
		if !c.Authorised && slices.Contains(picks, c.URL) {
			candidates[i].Authorised, candidates[i].PromptHashMatches = true, true
		}
	}
	return Preview(picks, candidates, s.load, s.caps, s.Pause().IsSome())
}

type PauseCause string

const (
	PauseOwner PauseCause = "owner"
	PauseUsage PauseCause = "usage"
)

type Pause struct {
	Cause PauseCause
	Since time.Time
}

func (s Snapshot) Pause() option.Option[Pause] {
	switch since, owner := s.ownerPausedAt.Get(); {
	case owner:
		return option.Some(Pause{Cause: PauseOwner, Since: since})
	case s.spendPaused:
		return option.Some(Pause{Cause: PauseUsage})
	}
	return option.None[Pause]()
}

type Wave struct {
	N       int
	Tickets []TicketURL
	Waits   []TicketURL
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

func CurrentWave(feature string, s Snapshot) (n, of int) {
	done := make(map[TicketURL]bool)
	for _, e := range s.Entries {
		done[e.Ticket.URL] = e.State.Glyph() == GlyphDone
	}
	waves := Waves(feature, s)
	for _, w := range waves {
		if slices.ContainsFunc(w.Tickets, func(u TicketURL) bool { return !done[u] }) {
			return w.N, len(waves)
		}
	}
	return 0, len(waves)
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
	LaunchID          int64
}

func (c LaunchCandidate) eligible() bool {
	if c.InFlight {
		return true
	}
	return c.Unlock.Unlocked && c.Authorised && c.PromptHashMatches && c.refusal() == ""
}

func (c LaunchCandidate) command() bool {
	step, ok := c.Next.Step.Get()
	return c.Next.Kind == workflow.NextRun && ok && step.Command != workflow.CommandNone
}

func (s Snapshot) LaunchQueue() []TicketURL {
	return LaunchPlan(s.launch, Load{}, Caps{Agents: math.MaxInt, Commands: math.MaxInt}, false)
}

func (s Snapshot) Concurrency() (Load, Caps) { return s.load, s.caps }

func partitionInFlight(candidates []LaunchCandidate) (inFlight, fresh []LaunchCandidate) {
	for _, c := range candidates {
		if c.InFlight {
			inFlight = append(inFlight, c)
		} else {
			fresh = append(fresh, c)
		}
	}
	return inFlight, fresh
}

func LaunchPlan(candidates []LaunchCandidate, load Load, caps Caps, spendPaused bool) []TicketURL {
	if spendPaused {
		return nil
	}

	inFlight, fresh := partitionInFlight(candidates)
	slices.SortStableFunc(fresh, func(a, b LaunchCandidate) int { return cmp.Compare(a.LaunchID, b.LaunchID) })

	var selected []TicketURL
	for _, c := range append(inFlight, fresh...) {
		if !c.eligible() || !load.fits(c.command(), caps) {
			continue
		}
		selected = append(selected, c.URL)
		load = load.charge(c.command())
	}
	return selected
}
