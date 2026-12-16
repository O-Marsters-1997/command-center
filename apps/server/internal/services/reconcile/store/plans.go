package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store/sqlc"
)

var (
	ErrNoPlan    = errors.New("no plan for the feature")
	ErrPlanState = errors.New("the plan is not in a state that allows this change")
)

type NewPlan struct {
	Feature          string
	SpecRef          string
	Spec             string
	Workflow         string
	WorkflowRevision int
	At               time.Time
}

type Plan struct {
	ID               int64
	Feature          string
	Version          int
	SpecRef          string
	Spec             string
	Workflow         string
	WorkflowRevision int
	State            workflow.PlanState
	File             *workflow.PlanFile
	Refusal          string
	CreatedAt        time.Time
	DecidedAt        time.Time
}

type PlanVersion struct {
	Version int
	State   workflow.PlanState
}

func (s *Store) InsertPlan(ctx context.Context, p NewPlan) (id int64, version int, err error) {
	row, err := s.q.InsertPlan(ctx, sqlc.InsertPlanParams{
		Feature: p.Feature, SpecRef: p.SpecRef, Spec: p.Spec, Workflow: p.Workflow,
		WorkflowRevision: int32(p.WorkflowRevision), CreatedAt: p.At,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("insert plan for %s: %w", p.Feature, err)
	}
	return row.ID, int(row.Version), nil
}

func (s *Store) ProposePlan(ctx context.Context, id int64, file workflow.PlanFile) error {
	body, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("marshal plan %d: %w", id, err)
	}
	n, err := s.q.SetPlanProposed(ctx, sqlc.SetPlanProposedParams{ID: id, Plan: body})
	return transitioned(id, workflow.PlanProposed, n, err)
}

func (s *Store) RefusePlan(ctx context.Context, id int64, reason string, at time.Time) error {
	n, err := s.q.SetPlanRefused(ctx, sqlc.SetPlanRefusedParams{
		ID: id, Refusal: sql.NullString{String: reason, Valid: true}, DecidedAt: sql.NullTime{Time: at, Valid: true},
	})
	return transitioned(id, workflow.PlanRefused, n, err)
}

func (s *Store) DecidePlan(ctx context.Context, id int64, from, to workflow.PlanState, at time.Time) error {
	switch to {
	case workflow.PlanApproved, workflow.PlanFiled, workflow.PlanDiscarded:
	case workflow.PlanPlanning, workflow.PlanProposed, workflow.PlanRefused:
		return fmt.Errorf("move plan %d to %s: %w", id, to, ErrPlanState)
	default:
		return fmt.Errorf("move plan %d to %s: %w", id, to, ErrPlanState)
	}
	n, err := s.q.DecidePlan(ctx, sqlc.DecidePlanParams{
		ID: id, FromState: string(from), State: string(to), DecidedAt: sql.NullTime{Time: at, Valid: true},
	})
	return transitioned(id, to, n, err)
}

func transitioned(id int64, to workflow.PlanState, rows int64, err error) error {
	switch {
	case err != nil:
		return fmt.Errorf("move plan %d to %s: %w", id, to, err)
	case rows == 0:
		return fmt.Errorf("move plan %d to %s: %w", id, to, ErrPlanState)
	}
	return nil
}

func (s *Store) LatestPlan(ctx context.Context, feature string) (Plan, error) {
	row, err := s.q.LatestPlan(ctx, feature)
	if errors.Is(err, sql.ErrNoRows) {
		return Plan{}, ErrNoPlan
	}
	if err != nil {
		return Plan{}, fmt.Errorf("read latest plan of %s: %w", feature, err)
	}
	p := Plan{
		ID: row.ID, Feature: row.Feature, Version: int(row.Version), SpecRef: row.SpecRef, Spec: row.Spec,
		Workflow: row.Workflow, WorkflowRevision: int(row.WorkflowRevision), State: workflow.PlanState(row.State),
		Refusal: row.Refusal.String, CreatedAt: row.CreatedAt, DecidedAt: row.DecidedAt.Time,
	}
	if len(row.Plan) > 0 && string(row.Plan) != "null" {
		var file workflow.PlanFile
		if err := json.Unmarshal(row.Plan, &file); err != nil {
			return Plan{}, fmt.Errorf("decode plan %d: %w", row.ID, err)
		}
		p.File = &file
	}
	return p, nil
}

type PlanRun struct {
	ID        int64
	Step      workflow.StepName
	Pgid      int
	StartedAt time.Time
	LogPath   string
	Ended     bool
	Passed    bool
}

type PlanningPlan struct {
	Plan
	Runs []PlanRun
}

func (s *Store) PlanningPlans(ctx context.Context) ([]PlanningPlan, error) {
	rows, err := s.q.PlanningPlans(ctx)
	if err != nil {
		return nil, fmt.Errorf("list planning plans: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	plans := make([]PlanningPlan, len(rows))
	index := make(map[int64]int, len(rows))
	for i, r := range rows {
		index[r.ID] = i
		plans[i].Plan = Plan{
			ID: r.ID, Feature: r.Feature, Version: int(r.Version), SpecRef: r.SpecRef, Spec: r.Spec,
			Workflow: r.Workflow, WorkflowRevision: int(r.WorkflowRevision), State: workflow.PlanPlanning,
		}
	}
	runs, err := s.q.PlanRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("list plan runs: %w", err)
	}
	for _, r := range runs {
		i, ok := index[r.PlanID.Int64]
		if !ok {
			continue
		}
		plans[i].Runs = append(plans[i].Runs, PlanRun{
			ID: r.ID, Step: workflow.StepName(r.Step), Pgid: int(r.Pgid.Int64), StartedAt: r.ProcStartedAt.Time,
			LogPath: r.LogPath.String, Ended: r.Outcome.Valid, Passed: r.Outcome.String == workflow.OutcomePassed.String(),
		})
	}
	return plans, nil
}

func (s *Store) InsertPlanRun(
	ctx context.Context, planID int64, step workflow.StepName, ref workflow.Ref,
) (int64, error) {
	id, err := s.q.InsertPlanRun(ctx, sqlc.InsertPlanRunParams{
		PlanID: sql.NullInt64{Int64: planID, Valid: true}, Step: string(step),
		Workflow: ref.Name, WorkflowRevision: int32(ref.Revision),
	})
	if err != nil {
		return 0, fmt.Errorf("insert run for plan %d: %w", planID, err)
	}
	return id, nil
}

func (s *Store) PlanVersions(ctx context.Context, feature string) ([]PlanVersion, error) {
	rows, err := s.q.PlanVersions(ctx, feature)
	if err != nil {
		return nil, fmt.Errorf("list plan versions of %s: %w", feature, err)
	}
	out := make([]PlanVersion, len(rows))
	for i, r := range rows {
		out[i] = PlanVersion{Version: int(r.Version), State: workflow.PlanState(r.State)}
	}
	return out, nil
}

type PlanRunRecord struct {
	ID      int64
	Step    workflow.StepName
	Started time.Time
	Outcome string
}

func (s *Store) PlanRunsOf(ctx context.Context, planID int64) ([]PlanRunRecord, error) {
	rows, err := s.q.PlanRunsOf(ctx, sql.NullInt64{Int64: planID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("list runs of plan %d: %w", planID, err)
	}
	out := make([]PlanRunRecord, len(rows))
	for i, r := range rows {
		out[i] = PlanRunRecord{
			ID: r.ID, Step: workflow.StepName(r.Step), Started: r.ProcStartedAt.Time, Outcome: r.Outcome.String,
		}
	}
	return out, nil
}
