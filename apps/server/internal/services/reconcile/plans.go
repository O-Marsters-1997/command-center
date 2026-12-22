package reconcile

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

var (
	ErrUnknownPlanner  = errors.New("the planner is not registered")
	ErrUnknownWorkflow = errors.New("the workflow is not registered")
)

type PlanJob struct {
	store.PlanningPlan
	Planner []workflow.Step
}

func (m *Module) StartPlan(
	ctx context.Context, feature, specRef, spec, planner string, now time.Time,
) (id int64, version int, err error) {
	if planner == "" {
		planner = config.DefaultPlanner
	}
	planners, err := m.workflows.Planners(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("read current planners: %w", err)
	}
	w, ok := planners[planner]
	if !ok {
		return 0, 0, fmt.Errorf("planner %q: %w", planner, ErrUnknownPlanner)
	}
	id, version, err = m.InsertPlan(ctx, store.NewPlan{
		Feature: feature, SpecRef: specRef, Spec: spec,
		Workflow: w.Ref.Name, WorkflowRevision: w.Ref.Revision, At: now,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("start plan: %w", err)
	}
	return id, version, nil
}

func (m *Module) PlanJobs(ctx context.Context) ([]PlanJob, error) {
	plans, err := m.PlanningPlans(ctx)
	if err != nil {
		return nil, fmt.Errorf("list planning plans: %w", err)
	}
	if len(plans) == 0 {
		return nil, nil
	}
	refs := make([]workflow.Ref, len(plans))
	for i, p := range plans {
		refs[i] = workflow.Ref{Name: p.Workflow, Revision: p.WorkflowRevision}
	}
	pinned, err := m.workflows.Revisions(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("load pinned planners: %w", err)
	}
	jobs := make([]PlanJob, len(plans))
	for i, p := range plans {
		jobs[i] = PlanJob{PlanningPlan: p, Planner: pinned[refs[i]].Planner}
	}
	return jobs, nil
}
