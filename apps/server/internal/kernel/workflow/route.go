package workflow

import (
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
