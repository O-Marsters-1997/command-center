package workflow

import (
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type Format string

const (
	FormatPassFail Format = "" // ccx/v1
	FormatRoutes   Format = "ccx/v2"
)

type RouteKind string

const (
	RouteStep RouteKind = "step"
	RouteDone RouteKind = "done"
	RoutePark RouteKind = "park"
)

type Route struct {
	Verdict Verdict
	Kind    RouteKind
	Step    StepName // set when Kind is RouteStep
	Commits bool     // this verdict claims the step made a commit
}

type Judges string

const (
	JudgesNothing Judges = ""
	JudgesCommit  Judges = "commit" // this exact commit, e.g. check
	JudgesChange  Judges = "change" // the ticket's own change, e.g. review
)

const (
	EventConflicts      StepName = "conflicts"
	EventRedCI          StepName = "redCI"
	EventReviewComments StepName = "reviewComments"
	EventMessages       StepName = "messages"
)

func (w Workflow) AgentSteps() []Step {
	return slices.DeleteFunc(slices.Concat(w.Steps, w.Events), func(s Step) bool {
		return s.Command != CommandNone || s.CarriesOn().IsSome()
	})
}

func (s Step) CarriesOn() option.Option[Route] {
	if len(s.Routes) != 1 || s.Routes[0].Verdict != "" {
		return option.None[Route]()
	}
	return option.Some(s.Routes[0])
}

func (s Step) route(e StepEvidence) option.Option[Route] {
	verdict, ok := s.Verdict(e).Get()
	if !ok {
		return option.None[Route]()
	}
	if e.Skipped {
		verdict = VerdictPassed
	}
	if i := slices.IndexFunc(s.Routes, func(r Route) bool { return r.Verdict == verdict }); i >= 0 {
		return option.Some(s.Routes[i])
	}
	return option.None[Route]()
}

func (w Workflow) isFixRound(from Step, r Route) bool {
	to, ok := w.step(r.Step).Get()
	return ok && from.Judges != JudgesNothing &&
		slices.ContainsFunc(to.Routes, func(out Route) bool { return out.Commits })
}

func (w Workflow) fixRoundsBefore(pass []StepRun) int {
	settling := pass[len(pass)-1].ID
	rounds := 0
	for _, run := range pass[:len(pass)-1] {
		s, ok := w.step(run.Step).Get()
		if !ok || run.ID == settling {
			continue
		}
		if r, ok := s.route(run.Evidence).Get(); ok && w.isFixRound(s, r) {
			rounds++
		}
	}
	return rounds
}

func (w Workflow) follow(pass []StepRun) Next {
	last := pass[len(pass)-1]
	cur, ok := w.step(last.Step).Get()
	if !ok {
		return unknownStep(last.Step)
	}
	if last.Evidence.Asked {
		return park(last.Step, last.Evidence)
	}
	r, ok := cur.route(last.Evidence).Get()
	switch {
	case !ok:
		return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf("step %s reported no listed verdict", last.Step))}
	case r.Commits && last.Evidence.Commits == 0:
		return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf(
			"step %s reported %s but made no commit", last.Step, r.Verdict))}
	}
	switch r.Kind {
	case RouteDone:
		return Next{Kind: NextDone, PR: w.pullRequestOf(pass)}
	case RoutePark:
		return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf("step %s ended %s", last.Step, r.Verdict))}
	case RouteStep:
	}
	target, ok := w.step(r.Step).Get()
	if !ok {
		return unknownStep(r.Step)
	}
	rounds := w.fixRoundsBefore(pass)
	cause := causeForward(pass, target.Name)
	repeat := Cause{Kind: CauseRound, Step: last.Step, Verdict: r.Verdict}
	switch {
	case w.isFixRound(cur, r):
		if rounds >= w.MaxFixRounds {
			return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf(
				"step %s ended %s after %d fix rounds", last.Step, r.Verdict, rounds))}
		}
		rounds++
		cause = repeat
	case target.Name == w.Steps[0].Name && cause.Kind == CauseStart:
		cause = repeat
	}
	return runStep(target, rounds, cause)
}
