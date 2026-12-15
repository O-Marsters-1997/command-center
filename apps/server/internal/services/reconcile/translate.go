package reconcile

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func Settings(in config.RepoSettings) derive.RepoSettings {
	return derive.RepoSettings{
		Tracker: in.Tracker, Stacking: in.Stacking, CompatCheck: in.CompatCheck, MergifySHA: in.MergifySHA,
		Deny: in.Deny, MCP: in.MCP, Protect: in.Protect, Checks: in.Checks, VerifyCommand: in.VerifyCommand,
		Raise:    derive.RaiseMode(in.Raise),
		Insights: derive.InsightsSettings{Stages: in.Insights.Stages, RollupChecks: in.Insights.RollupChecks},
	}
}
