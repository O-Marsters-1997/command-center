package derive

import (
	"cmp"
	"slices"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

const (
	BuildingStageKey = "building"
	firstRun         = "start"
)

type Stage struct {
	Key   string
	Label string
}

type StateFact struct {
	State     string
	EnteredAt time.Time
}

type StageTime struct {
	Stage Stage
	Time  time.Duration
}

type RepeatCause struct {
	Kind, Step, Verdict, Input string
	Runs                       int
	Time                       time.Duration
	SpendUSD                   float64
}

type StepTime struct {
	Step     string
	Runs     int
	Time     time.Duration
	SpendUSD float64
	Repeats  []RepeatCause
}

type Breakdown struct {
	Tickets      int
	Stages       []StageTime
	Steps        []StepTime
	BetweenSteps time.Duration
	Unrecorded   int // merged tickets with no stage history
}

type span struct{ from, to time.Time }

func (s span) within(o span) span {
	if o.from.After(s.from) {
		s.from = o.from
	}
	if o.to.Before(s.to) {
		s.to = o.to
	}
	return s
}

func (s span) length() time.Duration { return max(s.to.Sub(s.from), 0) }

func deriveBreakdown(f TicketFacts, stageOf map[string]Stage) option.Option[Breakdown] {
	merged, ok := f.MergedAt.Get()
	if !ok {
		return option.None[Breakdown]()
	}
	launched, ok := f.LaunchedAt.Get()
	if !ok || len(f.States) == 0 {
		return option.Some(Breakdown{Unrecorded: 1})
	}
	b := Breakdown{Tickets: 1}
	building := b.addStages(f.States, span{launched, merged}, stageOf)
	b.addSteps(f.Runs, building)
	return option.Some(b)
}

func SumBreakdowns(tickets []TicketFacts, stageOf map[string]Stage) Breakdown {
	var sum Breakdown
	for _, f := range tickets {
		if b, ok := deriveBreakdown(f, stageOf).Get(); ok {
			sum.add(b)
		}
	}
	slices.SortStableFunc(sum.Stages, func(a, b StageTime) int { return cmp.Compare(b.Time, a.Time) })
	slices.SortStableFunc(sum.Steps, func(a, b StepTime) int { return cmp.Compare(b.Time, a.Time) })
	for _, step := range sum.Steps {
		slices.SortStableFunc(step.Repeats, func(a, b RepeatCause) int { return cmp.Compare(b.Time, a.Time) })
	}
	return sum
}

func (b *Breakdown) add(o Breakdown) {
	b.Tickets += o.Tickets
	b.Unrecorded += o.Unrecorded
	b.BetweenSteps += o.BetweenSteps
	for _, s := range o.Stages {
		at := b.stage(s.Stage)
		b.Stages[at].Time += s.Time
	}
	for _, s := range o.Steps {
		at := b.step(s.Step)
		b.Steps[at].Runs += s.Runs
		b.Steps[at].Time += s.Time
		b.Steps[at].SpendUSD += s.SpendUSD
		for _, r := range s.Repeats {
			b.Steps[at].addRepeat(r)
		}
	}
}

func (s *StepTime) addRepeat(r RepeatCause) {
	at := slices.IndexFunc(s.Repeats, func(c RepeatCause) bool { return c.cause() == r.cause() })
	if at < 0 {
		s.Repeats = append(s.Repeats, r)
		return
	}
	s.Repeats[at].Runs += r.Runs
	s.Repeats[at].Time += r.Time
	s.Repeats[at].SpendUSD += r.SpendUSD
}

func (c RepeatCause) cause() RepeatCause {
	c.Runs, c.Time, c.SpendUSD = 0, 0, 0
	return c
}

func (b *Breakdown) stage(stage Stage) int {
	at := slices.IndexFunc(b.Stages, func(t StageTime) bool { return t.Stage.Key == stage.Key })
	if at < 0 {
		at = len(b.Stages)
		b.Stages = append(b.Stages, StageTime{Stage: stage})
	}
	return at
}

func (b *Breakdown) step(name string) int {
	at := slices.IndexFunc(b.Steps, func(t StepTime) bool { return t.Step == name })
	if at < 0 {
		at = len(b.Steps)
		b.Steps = append(b.Steps, StepTime{Step: name})
	}
	return at
}

func (b *Breakdown) addStages(history []StateFact, life span, stageOf map[string]Stage) []span {
	states := slices.Clone(history)
	slices.SortStableFunc(states, func(a, c StateFact) int { return a.EnteredAt.Compare(c.EnteredAt) })

	var building []span
	for i, s := range states {
		held := span{s.EnteredAt, life.to}
		if i == 0 && life.from.Before(held.from) {
			held.from = life.from
		}
		if i+1 < len(states) {
			held.to = states[i+1].EnteredAt
		}
		held = held.within(life)
		if held.length() == 0 {
			continue
		}
		stage, known := stageOf[s.State]
		if !known {
			stage = Stage{Key: s.State, Label: s.State}
		}
		if stage.Key == BuildingStageKey {
			building = append(building, held)
		}
		at := b.stage(stage)
		b.Stages[at].Time += held.length()
	}
	return building
}

func (b *Breakdown) addSteps(all []RunFact, building []span) {
	runs := slices.Clone(all)
	slices.SortStableFunc(runs, func(a, c RunFact) int { return a.StartedAt.Compare(c.StartedAt) })

	for _, s := range building {
		b.BetweenSteps += s.length()
	}
	var counted time.Time
	for _, run := range runs {
		var took time.Duration
		if !run.StartedAt.IsZero() {
			ran := span{run.StartedAt, run.EndedAt}
			if counted.After(ran.from) {
				ran.from = counted
			}
			for _, s := range building {
				took += ran.within(s).length()
			}
			if run.EndedAt.After(counted) {
				counted = run.EndedAt
			}
		}
		b.BetweenSteps -= took

		at := b.step(cmp.Or(run.Step, run.Kind))
		b.Steps[at].Runs++
		b.Steps[at].Time += took
		b.Steps[at].SpendUSD += run.WeightUSD
		if run.Cause.Kind == firstRun {
			continue
		}
		repeat := run.Cause
		repeat.Runs, repeat.Time, repeat.SpendUSD = 1, took, run.WeightUSD
		b.Steps[at].addRepeat(repeat)
	}
}
