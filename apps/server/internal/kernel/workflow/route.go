package workflow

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

type Inputs struct {
	RedCI          StepName
	ReviewComments StepName
	Conflicts      StepName
	Messages       StepName
}
