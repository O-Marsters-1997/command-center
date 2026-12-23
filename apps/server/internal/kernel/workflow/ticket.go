package workflow

import "github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"

type Reason string

const MissingDependencyMarker = "MISSING-DEPENDENCY:"

type Ticket struct {
	URL                 kernel.TicketURL
	Repo                string
	Branch              string
	Feature             string
	BlockedBy           []kernel.TicketURL
	Title               string
	Body                string
	WorkedExampleBranch string
	LaunchContext       string
	Choice              AgentChoice
	Choices             []StepChoice
}

func (t Ticket) Ref() kernel.BranchRef { return kernel.BranchRef{Repo: t.Repo, Branch: t.Branch} }

type ConflictAt struct {
	BranchTip kernel.SHA
	BaseTip   kernel.SHA
}
