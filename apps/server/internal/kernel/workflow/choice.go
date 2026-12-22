package workflow

import (
	"cmp"
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type StepChoice struct {
	Step   StepName
	Choice AgentChoice
}

func (s Step) Resolve(picked AgentChoice, choices []StepChoice, launch AgentChoice) AgentChoice {
	var chosen AgentChoice
	if i := slices.IndexFunc(choices, func(c StepChoice) bool { return c.Step == s.Name }); i >= 0 {
		chosen = choices[i].Choice
	}
	out := AgentChoice{Model: cmp.Or(s.Model, picked.Model, chosen.Model, launch.Model)}
	for _, e := range []option.Option[Effort]{s.Effort, picked.Effort, chosen.Effort, launch.Effort} {
		if e.IsSome() {
			out.Effort = e
			break
		}
	}
	return out
}
