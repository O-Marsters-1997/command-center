package settings

import (
	"slices"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

const (
	FollowUpModel  Key = "followup.model"
	FollowUpEffort Key = "followup.effort"
)

type FollowUp struct {
	Model  string
	Effort workflow.Effort
}

func (o Owner) FollowUp() FollowUp {
	model := o.FollowUpModel.UnwrapOr(config.AgentModel)
	if !slices.Contains(config.AgentModels(), model) {
		model = config.AgentModel
	}
	return FollowUp{Model: model, Effort: o.FollowUpEffort.UnwrapOr(workflow.EffortMedium)}
}
