package loop

import (
	"context"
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
		return handled{}, err
	}
	err = l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanProposed, reconcile.PlanDiscarded, l.clock.Now())
	if errors.Is(err, reconcile.ErrPlanState) {
		return failedWith(fmt.Sprintf("the latest plan is %s, not proposed", plan.State)), nil
	}
	if err != nil {
		return handled{}, err
	}
	return succeeded, nil
}

func (l *Loop) approvePlan(ctx context.Context, in derive.Input, feature string) (handled, error) {
	plan, err := l.reconcile.LatestPlan(ctx, feature)
	switch {
	case errors.Is(err, reconcile.ErrNoPlan):
		return failedWith("the feature has no plan"), nil
	case err != nil:
		return handled{}, err
	case plan.State != reconcile.PlanProposed || plan.File == nil:
		return failedWith(fmt.Sprintf("the latest plan is %s, not proposed", plan.State)), nil
	}
	now := l.clock.Now()
	if err := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanProposed, reconcile.PlanApproved, now); err != nil {
		return handled{}, err
	}
	if err := l.repos.FilePlan(ctx, feature, *plan.File); err != nil {
		return failedWith(err.Error()), nil
	}
	if err := l.reconcile.DecidePlan(ctx, plan.ID, reconcile.PlanApproved, reconcile.PlanFiled, now); err != nil {
		return handled{}, err
	}
	if err := l.importFeature(ctx, in, feature, ""); err != nil {
		return handled{}, err
	}
	return succeeded, nil
}
