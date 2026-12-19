package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func (s *Store) OwnerSettings(ctx context.Context) (settings.Owner, error) {
	row, err := s.q.GetOwnerSettings(ctx)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return settings.Owner{}, nil
	case err != nil:
		return settings.Owner{}, fmt.Errorf("select owner settings: %w", err)
	}
	owner := settings.Owner{
		MaxAgents: optInt16(row.MaxAgents), MaxCommands: optInt16(row.MaxCommands),
		SpendLimit5h:   optInt16(row.SpendLimit5h),
		FollowUpModel:  option.None[string](),
		FollowUpEffort: option.None[workflow.Effort](),
		Plan:           option.None[spend.Plan](),
	}
	if row.FollowupModel.Valid {
		owner.FollowUpModel = option.Some(row.FollowupModel.String)
	}
	if row.FollowupEffort.Valid {
		owner.FollowUpEffort = option.Some(workflow.Effort(row.FollowupEffort.String))
	}
	if row.SubscriptionPlan.Valid {
		owner.Plan = option.Some(spend.Plan(row.SubscriptionPlan.String))
	}
	return owner, nil
}

func (s *Store) SaveOwnerSettings(ctx context.Context, o settings.Owner, now time.Time) error {
	err := s.q.PutOwnerSettings(ctx, sqlc.PutOwnerSettingsParams{
		MaxAgents: nullInt16(o.MaxAgents), MaxCommands: nullInt16(o.MaxCommands),
		SpendLimit5h:     nullInt16(o.SpendLimit5h),
		FollowupModel:    nullString(o.FollowUpModel),
		FollowupEffort:   sql.NullString{String: string(o.FollowUpEffort.UnwrapOr("")), Valid: o.FollowUpEffort.IsSome()},
		SubscriptionPlan: sql.NullString{String: string(o.Plan.UnwrapOr("")), Valid: o.Plan.IsSome()},
		UpdatedAt:        now.UTC(),
	})
	if err != nil {
		return fmt.Errorf("upsert owner settings: %w", err)
	}
	return nil
}

func nullInt16(o option.Option[int]) sql.NullInt16 {
	return sql.NullInt16{Int16: int16(o.UnwrapOr(0)), Valid: o.IsSome()}
}

func optInt16(n sql.NullInt16) option.Option[int] {
	if !n.Valid {
		return option.None[int]()
	}
	return option.Some(int(n.Int16))
}
