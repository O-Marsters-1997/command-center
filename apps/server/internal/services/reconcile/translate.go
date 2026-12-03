package reconcile

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func Workflows(in map[string]config.Workflow) map[string]workflow.Workflow {
	out := make(map[string]workflow.Workflow, len(in))
	for name, w := range in {
		steps := make([]workflow.Step, len(w.Steps))
		for i, s := range w.Steps {
			steps[i] = workflow.Step{
				Name: workflow.StepName(s.Name), Command: s.Command, Model: s.Model, Tools: s.Tools,
				Prompt: s.Prompt, Writes: s.Writes, OnFail: s.OnFail,
			}
		}
		out[name] = workflow.Workflow{Name: w.Name, Hash: w.Hash, Steps: steps, MaxFixRounds: w.MaxFixRounds}
	}
	return out
}

func Settings(in config.RepoSettings) derive.RepoSettings {
	return derive.RepoSettings{
		Tracker: in.Tracker, Stacking: in.Stacking, CompatCheck: in.CompatCheck, MergifySHA: in.MergifySHA,
		Deny: in.Deny, MCP: in.MCP, Protect: in.Protect, Checks: in.Checks, VerifyCommand: in.VerifyCommand,
		Raise:    derive.RaiseMode(in.Raise),
		Insights: derive.InsightsSettings{Stages: in.Insights.Stages, RollupChecks: in.Insights.RollupChecks},
	}
}
