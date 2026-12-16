package derive

import (
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
)

var allOutcomes = []Outcome{OutcomePush, OutcomeFailed, OutcomeCutFailed, OutcomeAsked, OutcomeContinued, OutcomePassed}

func AllOutcomes() []Outcome { return slices.Clone(allOutcomes) }

func ParseOutcome(s string) (Outcome, error) {
	for _, o := range allOutcomes {
		if o.String() == s {
			return o, nil
		}
	}
	return 0, fmt.Errorf("unknown outcome %q", s)
}

const emptyQuestion = "(the agent asked without writing a question)"

func Asked(kind RunKind, questionFile option.Option[string]) option.Option[string] {
	if !kind.Steerable() || questionFile.IsNone() {
		return option.None[string]()
	}
	question := strings.TrimSpace(strings.ToValidUTF8(questionFile.Unwrap(), ""))
	if question == "" {
		return option.Some(emptyQuestion)
	}
	return option.Some(question)
}

func NextFor(w workflow.Workflow, history []workflow.StepRun, in workflow.Input) workflow.Next {
	return w.Next(history, in)
}

func Settled(w workflow.Workflow, passes []workflow.StepRun, run workflow.StepRun) Outcome {
	switch next := NextFor(w, append(slices.Clone(passes), run), workflow.Input{}); next.Kind {
	case workflow.NextDone:
		return OutcomePush
	case workflow.NextRun:
		i := slices.IndexFunc(w.Steps, func(s workflow.Step) bool { return s.Name == run.Step })
		if i >= 0 && w.Steps[i].Passed(run.Evidence) {
			return OutcomePassed
		}
	case workflow.NextPark:
	}
	return OutcomeFailed
}
