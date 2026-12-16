package loop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func (l *Loop) applyPlanIntents(ctx context.Context, in derive.Input) error {
	err := l.eachPendingIntent(ctx, in, derive.VerbDiscardPlan, func(intent derive.Intent) (handled, error) {
		return l.discardPlan(ctx, string(intent.Ticket))
	})
	if err != nil {
		return fmt.Errorf("discard plan: %w", err)
	}
	err = l.eachPendingIntent(ctx, in, derive.VerbRequestPlanChanges, func(intent derive.Intent) (handled, error) {
		return l.requestPlanChanges(ctx, string(intent.Ticket), intent.Payload)
	})
	if err != nil {
		return fmt.Errorf("request plan changes: %w", err)
	}
	return l.eachPendingIntent(ctx, in, derive.VerbApprovePlan, func(intent derive.Intent) (handled, error) {
		return l.approvePlan(ctx, in, string(intent.Ticket))
	})
}

func (l *Loop) discardPlan(ctx context.Context, feature string) (handled, error) {
	plan, err := l.reconcile.LatestPlan(ctx, feature)
	switch {
	case errors.Is(err, reconcile.ErrNoPlan):
		return failedWith("the feature has no plan"), nil
	case err != nil:
		return handled{}, fmt.Errorf("read latest plan: %w", err)
	}
	err = l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanProposed, reconcile.PlanDiscarded, l.clock.Now())
	if errors.Is(err, reconcile.ErrPlanState) {
		return failedWith(fmt.Sprintf("the latest plan is %s, not proposed", plan.State)), nil
	}
	if err != nil {
		return handled{}, fmt.Errorf("discard plan %d: %w", plan.ID, err)
	}
	return succeeded, nil
}

func (l *Loop) requestPlanChanges(ctx context.Context, feature, note string) (handled, error) {
	plan, err := l.reconcile.LatestPlan(ctx, feature)
	switch {
	case errors.Is(err, reconcile.ErrNoPlan):
		return failedWith("the feature has no plan"), nil
	case err != nil:
		return handled{}, fmt.Errorf("read latest plan: %w", err)
	case plan.State != reconcile.PlanProposed || plan.File == nil:
		return failedWith(fmt.Sprintf("the latest plan is %s, not proposed", plan.State)), nil
	}
	previous, err := json.MarshalIndent(plan.File, "", "  ")
	if err != nil {
		return handled{}, fmt.Errorf("encode plan %d: %w", plan.ID, err)
	}
	now := l.clock.Now()
	if err := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanProposed, reconcile.PlanDiscarded, now); err != nil {
		return handled{}, fmt.Errorf("discard plan %d: %w", plan.ID, err)
	}
	spec := fmt.Sprintf("%s\n\n## Changes requested on version %d\n\n%s\n\n## Version %d\n\n```json\n%s\n```\n",
		plan.Spec, plan.Version, note, plan.Version, previous)
	if _, _, err := l.reconcile.StartPlan(ctx, feature, plan.SpecRef, spec, plan.Workflow, now); err != nil {
		restoreErr := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanDiscarded, reconcile.PlanProposed, now)
		if restoreErr != nil {
			return handled{}, errors.Join(err, restoreErr)
		}
		return failedWith(err.Error()), nil
	}
	return succeeded, nil
}

func (l *Loop) approvePlan(ctx context.Context, in derive.Input, feature string) (handled, error) {
	plan, err := l.reconcile.LatestPlan(ctx, feature)
	switch {
	case errors.Is(err, reconcile.ErrNoPlan):
		return failedWith("the feature has no plan"), nil
	case err != nil:
		return handled{}, fmt.Errorf("read latest plan: %w", err)
	case plan.State != reconcile.PlanProposed || plan.File == nil:
		return failedWith(fmt.Sprintf("the latest plan is %s, not proposed", plan.State)), nil
	}
	now := l.clock.Now()
	if err := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanProposed, reconcile.PlanApproved, now); err != nil {
		return handled{}, fmt.Errorf("approve plan %d: %w", plan.ID, err)
	}
	if err := l.repos.FilePlan(ctx, feature, *plan.File); err != nil {
		restoreErr := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanApproved, reconcile.PlanProposed, now)
		if restoreErr != nil {
			return handled{}, errors.Join(err, restoreErr)
		}
		return failedWith(err.Error()), nil
	}
	if err := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanApproved, reconcile.PlanFiled, now); err != nil {
		return handled{}, fmt.Errorf("file plan %d: %w", plan.ID, err)
	}
	if err := l.importFeature(ctx, in, feature, ""); err != nil {
		return handled{}, err
	}
	return succeeded, nil
}
