package workflow

import (
	"cmp"
	"slices"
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
	return AgentChoice{
		Model:  cmp.Or(s.Model, picked.Model, chosen.Model, launch.Model),
		Effort: cmp.Or(s.Effort, picked.Effort, chosen.Effort, launch.Effort),
	}
}
