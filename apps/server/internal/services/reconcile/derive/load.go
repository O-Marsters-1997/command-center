package derive

import (
	"slices"
	"time"
)

const CommandDeadline = 10 * time.Minute

type Caps struct {
	Agents   int
	Commands int
}

type Load struct {
	Agents   int
	Commands int
}

func (l Load) charge(command bool) Load {
	if command {
		l.Commands++
	} else {
		l.Agents++
	}
	return l
}

func (l Load) fits(command bool, caps Caps) bool {
	if command {
		return l.Commands < caps.Commands
	}
	return l.Agents < caps.Agents
}

func (s Snapshot) Overdue() []RunID {
	var ids []RunID
	for _, run := range s.runs {
		started := run.ProcStartedAt
		live := run.Pgid.IsSome() && run.Outcome.IsNone()
		if run.Kind == RunKindCommand && live && started.IsSome() && s.now.Sub(started.Unwrap()) > CommandDeadline {
			ids = append(ids, run.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

func (s Snapshot) NextDeadline() time.Time {
	var next time.Time
	consider := func(t time.Time) {
		if t.After(s.now) && (next.IsZero() || t.Before(next)) {
			next = t
		}
	}
	for _, intents := range s.held {
		for _, i := range intents {
			consider(i.HoldUntil)
		}
	}
	for _, run := range s.runs {
		started := run.ProcStartedAt
		if run.Kind == RunKindCommand && run.Pgid.IsSome() && run.Outcome.IsNone() && started.IsSome() {
			consider(started.Unwrap().Add(CommandDeadline + time.Nanosecond))
		}
	}
	return next
}
