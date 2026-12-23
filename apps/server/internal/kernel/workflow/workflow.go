package workflow

import (
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
)

type StepName string

type CommandKind string

const (
	CommandNone   CommandKind = ""
	CommandSetup  CommandKind = "setup"
	CommandVerify CommandKind = "verify"
)

type Ref struct {
	Name     string
	Revision int
}

type Step struct {
	Name    StepName
	Command CommandKind           `json:",omitempty"`
	Model   string                `json:",omitempty"`
	Effort  option.Option[Effort] `json:",omitzero"`
	Tools   []string              `json:",omitempty"`
	Prompt  string                `json:",omitempty"`
	Writes  bool                  `json:",omitempty"`
	Resumes bool                  `json:",omitempty"`
	Judges  Judges                `json:",omitempty"`
	Routes  []Route               `json:",omitempty"`
}

type Workflow struct {
	Ref          Ref
	Hash         string
	Steps        []Step
	Planner      []Step `json:",omitempty"`
	MaxFixRounds int    `json:",omitempty"`
	OnFailure    option.Option[StepName]
	Messages     StepName `json:",omitempty"`
	PullRequest  option.Option[StepName]
	Format       Format `json:",omitempty"`
	Events       []Step `json:",omitempty"`
}

type StepEvidence struct {
	ExitCode option.Option[int]
	Commits  int
	Handoff  option.Option[string]
	Asked    bool
	Skipped  bool
	Reported option.Option[Verdict] // what the agent said, listed or not
}

type StepRun struct {
	ID       kernel.RunID
	Step     StepName
	Evidence StepEvidence
	Input    InputKind
	InputKey string
	Session  string
	Baseline string
	Cause    Cause
}

type NextKind int

const (
	NextRun  NextKind = 1
	NextDone NextKind = 2
	NextPark NextKind = 3
)

type Next struct {
	Kind   NextKind
	Step   option.Option[Step]
	Resume option.Option[string]
	Input  Input
	Round  int
	Reason Reason
	PR     option.Option[delivery.PullRequest]
	Cause  Cause // set when Kind is NextRun
}

const FindingsMarker = "FINDINGS"

func (s Step) Passed(e StepEvidence) bool {
	switch {
	case e.Asked:
		return false
	case s.Command != CommandNone:
		return e.Skipped || e.ExitCode.IsSome() && e.ExitCode.Unwrap() == 0
	case len(s.Routes) > 0:
		return s.route(e).IsSome()
	case s.Writes:
		handoff := strings.TrimSpace(e.Handoff.UnwrapOr(""))
		return handoff != "" && !strings.HasPrefix(handoff, FindingsMarker)
	}
	return e.Commits > 0
}

func (w Workflow) step(name StepName) option.Option[Step] {
	if i := slices.IndexFunc(w.Steps, func(s Step) bool { return s.Name == name }); i >= 0 {
		return option.Some(w.Steps[i])
	}
	return option.None[Step]()
}

func (w Workflow) Command(name StepName) bool {
	s := w.step(name)
	return s.IsSome() && s.Unwrap().Command != CommandNone
}

func (w Workflow) fix() option.Option[Step] {
	if w.OnFailure.IsNone() {
		return option.None[Step]()
	}
	return w.step(w.OnFailure.Unwrap())
}

func (w Workflow) Pass(history []StepRun) []StepRun {
	if len(w.Steps) == 0 {
		return nil
	}
	if w.Format != FormatRoutes {
		return fromLatest(history, w.Steps[0].Name)
	}
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Step == w.Steps[0].Name && history[i].Cause.Kind == CauseStart {
			return history[i:]
		}
	}
	return history
}

func (w Workflow) Next(history []StepRun, in Input) Next {
	if len(w.Steps) == 0 {
		return Next{Kind: NextDone}
	}
	pass := w.Pass(history)
	if in.Kind != InputNone && !answered(history, in) {
		return w.answer(history, pass, in)
	}
	if len(pass) == 0 {
		return runStep(w.Steps[0], 0, Cause{Kind: CauseStart})
	}
	if w.Format == FormatRoutes {
		return w.follow(pass)
	}
	fix := w.fix()
	rounds := 0
	var failed StepName
	for _, r := range pass {
		if fix.IsSome() && r.Step == fix.Unwrap().Name {
			rounds++
		} else {
			failed = r.Step
		}
	}
	last := pass[len(pass)-1]
	cur := w.step(last.Step)
	if cur.IsNone() {
		return unknownStep(last.Step)
	}
	passed := cur.Unwrap().Passed(last.Evidence)

	if fix.IsSome() && last.Step == fix.Unwrap().Name {
		if !passed {
			return park(last.Step, last.Evidence)
		}
		again := w.step(failed)
		if again.IsNone() {
			return unknownStep(failed)
		}
		return runStep(again.Unwrap(), rounds, causeAfterFix(last, failed))
	}

	forward := slices.DeleteFunc(slices.Clone(w.Steps), func(s Step) bool {
		return fix.IsSome() && s.Name == fix.Unwrap().Name
	})
	i := slices.IndexFunc(forward, func(s Step) bool { return s.Name == last.Step })
	final := i == len(forward)-1
	switch {
	case last.Evidence.Asked:
		return park(last.Step, last.Evidence)
	case final && last.Evidence.Commits > 0 && (cur.Unwrap().Command == CommandNone || passed):
		return Next{Kind: NextDone, PR: w.pullRequestOf(pass)}
	case final:
		return park(last.Step, last.Evidence)
	case passed:
		return runStep(forward[i+1], rounds, causeForward(pass, forward[i+1].Name))
	case fix.IsSome() && rounds < w.MaxFixRounds:
		verdict := cur.Unwrap().Verdict(last.Evidence).UnwrapOr(VerdictFailed)
		return runStep(fix.Unwrap(), rounds+1, Cause{Kind: CauseRound, Step: last.Step, Verdict: verdict})
	case fix.IsSome():
		return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf(
			"step %s still failing after %d fix rounds", last.Step, rounds))}
	}
	return park(last.Step, last.Evidence)
}

func (w Workflow) pullRequestOf(pass []StepRun) option.Option[delivery.PullRequest] {
	none := option.None[delivery.PullRequest]()
	if w.PullRequest.IsNone() {
		return none
	}
	for i := len(pass) - 1; i >= 0; i-- {
		if pass[i].Step != w.PullRequest.Unwrap() {
			continue
		}
		if pr, ok := delivery.ParsePR(pass[i].Evidence.Handoff.UnwrapOr("")); ok {
			return option.Some(pr)
		}
		return none
	}
	return none
}

func (w Workflow) answer(history, pass []StepRun, in Input) Next {
	target := w.Messages
	if in.Kind == InputCILog && w.OnFailure.IsSome() {
		target = w.OnFailure.Unwrap()
	}
	step := w.step(target)
	if step.IsNone() {
		return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf("no step takes %s input", in.Kind))}
	}
	n := Next{
		Kind: NextRun, Step: step, Input: in, Resume: option.None[string](),
		Cause: Cause{Kind: CauseInput, Input: in.Kind},
	}
	if in.Kind == InputCILog {
		rounds := 0
		for _, r := range history {
			if r.Input == InputCILog {
				rounds++
			}
		}
		for _, r := range pass {
			if r.Input != InputCILog && w.OnFailure.IsSome() && r.Step == target {
				rounds++
			}
		}
		if rounds >= w.MaxFixRounds {
			return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf(
				"CI still failing after %d fix rounds", rounds))}
		}
		n.Round = rounds + 1
	}
	if step.Unwrap().Resumes {
		n.Resume = w.Session(pass)
	}
	return n
}

func (w Workflow) Session(pass []StepRun) option.Option[string] {
	for i := len(pass) - 1; i >= 0; i-- {
		if s := w.step(pass[i].Step); pass[i].Session != "" && s.IsSome() && s.Unwrap().Resumes {
			return option.Some(pass[i].Session)
		}
	}
	return option.None[string]()
}

func answered(history []StepRun, in Input) bool {
	return in.Key != "" && slices.ContainsFunc(history, func(r StepRun) bool { return r.InputKey == in.Key })
}

func fromLatest(pass []StepRun, first StepName) []StepRun {
	for i := len(pass) - 1; i >= 0; i-- {
		if pass[i].Step == first {
			return pass[i:]
		}
	}
	return pass
}

func runStep(s Step, round int, cause Cause) Next {
	return Next{Kind: NextRun, Step: option.Some(s), Round: round, Cause: cause}
}

func park(step StepName, e StepEvidence) Next {
	why := "failed"
	if e.Asked {
		why = "asked"
	}
	return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf("step %s ended %s", step, why))}
}

func unknownStep(step StepName) Next {
	return Next{Kind: NextPark, Reason: Reason(fmt.Sprintf("step %s is not in the workflow", step))}
}

func ComposeStep(t Ticket, step Step, pass []StepRun) string {
	var b strings.Builder
	b.WriteString(step.Prompt)
	fmt.Fprintf(&b, "\n\n## Ticket\n\n%s", t.URL)
	if t.WorkedExampleBranch != "" {
		fmt.Fprintf(&b, "\n\n## Worked example: %[1]s\n\nRead the diff:\n\n    git diff %[2]s...%[1]s",
			t.WorkedExampleBranch, repo.DefaultBaseBranch)
	}
	if t.LaunchContext != "" {
		b.WriteString("\n\n## Launch context\n\n" + t.LaunchContext)
	}
	for _, r := range pass {
		if r.Evidence.Handoff.IsSome() {
			fmt.Fprintf(&b, "\n\n## Handoff from %s\n\n%s", r.Step, r.Evidence.Handoff.Unwrap())
		}
	}
	return b.String()
}
