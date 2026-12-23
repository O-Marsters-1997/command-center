package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/store/sqlc"
)

type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func pullRequest(t pgtype.Text) option.Option[workflow.StepName] {
	if !t.Valid {
		return option.None[workflow.StepName]()
	}
	return option.Some(workflow.StepName(t.String))
}

func (s *Store) Apply(
	ctx context.Context,
	w workflow.Workflow,
	source string,
	now time.Time,
) (revision int, changed bool, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("begin: %w", err)
	}
	revision, changed, err = apply(ctx, s.q.WithTx(tx), w, source, now)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			err = errors.Join(err, rbErr)
		}
		return 0, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, false, fmt.Errorf("commit: %w", err)
	}
	return revision, changed, nil
}

func apply(ctx context.Context, q *sqlc.Queries, w workflow.Workflow, source string, now time.Time) (int, bool, error) {
	if _, err := q.LockWorkflow(ctx, w.Ref.Name); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, fmt.Errorf("lock workflow: %w", err)
	}
	cur, err := q.CurrentWorkflowRevision(ctx, w.Ref.Name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, false, fmt.Errorf("select current revision: %w", err)
	}
	isFactory := len(w.Steps) > 0
	held, heldHash := cur.Revision, cur.FactoryHash
	if !isFactory {
		held, heldHash = cur.PlannerRevision, cur.PlannerHash
	}
	if held.Valid && heldHash.String == w.Hash {
		return int(held.Int32), false, nil
	}
	revision := cur.Latest + 1
	if err := q.UpsertWorkflow(ctx, heads(w, cur, revision)); err != nil {
		return 0, false, fmt.Errorf("upsert workflow: %w", err)
	}
	err = q.InsertWorkflowRevision(ctx, sqlc.InsertWorkflowRevisionParams{
		Workflow: w.Ref.Name, Revision: revision, Hash: w.Hash, MaxFixRounds: int32(w.MaxFixRounds),
		OnFailure: text(string(w.OnFailure.UnwrapOr(""))), Messages: text(string(w.Messages)),
		PullRequest: text(string(w.PullRequest.UnwrapOr(""))), Source: source,
		CreatedAt: pgtype.Timestamptz{Time: now.UTC(), Valid: true}, Format: string(w.Format),
	})
	if err != nil {
		return 0, false, fmt.Errorf("insert revision: %w", err)
	}
	sections := map[string][]workflow.Step{sectionFactory: w.Steps, sectionPlanner: w.Planner, sectionEvent: w.Events}
	for section, steps := range sections {
		for i, st := range steps {
			tools := st.Tools
			if tools == nil {
				tools = []string{}
			}
			err := q.InsertWorkflowStep(ctx, sqlc.InsertWorkflowStepParams{
				Workflow: w.Ref.Name, Revision: revision, Section: section, Position: int32(i), Name: string(st.Name),
				Command: text(string(st.Command)), Model: text(st.Model), Effort: text(string(st.Effort.UnwrapOr(""))),
				Tools: tools, Prompt: text(st.Prompt), Writes: st.Writes, Resumes: st.Resumes,
				Judges: text(string(st.Judges)),
			})
			if err != nil {
				return 0, false, fmt.Errorf("insert %s step %s: %w", section, st.Name, err)
			}
		}
	}
	for _, section := range []string{sectionFactory, sectionEvent} {
		for _, st := range sections[section] {
			for i, r := range st.Routes {
				err := q.InsertWorkflowRoute(ctx, sqlc.InsertWorkflowRouteParams{
					Workflow: w.Ref.Name, Revision: revision, Section: section, Step: string(st.Name), Position: int32(i),
					Verdict: string(r.Verdict), Kind: string(r.Kind), ToStep: text(string(r.Step)), Commits: r.Commits,
				})
				if err != nil {
					return 0, false, fmt.Errorf("insert %s step %s route %s: %w", section, st.Name, r.Verdict, err)
				}
			}
		}
	}
	return int(revision), true, nil
}

func heads(w workflow.Workflow, cur sqlc.CurrentWorkflowRevisionRow, revision int32) sqlc.UpsertWorkflowParams {
	out := sqlc.UpsertWorkflowParams{Name: w.Ref.Name, Revision: cur.Revision, PlannerRevision: cur.PlannerRevision}
	next := pgtype.Int4{Int32: revision, Valid: true}
	if len(w.Steps) > 0 {
		droppedOwnPlanner := w.Format == workflow.FormatPassFail && cur.PlannerRevision == cur.Revision
		if droppedOwnPlanner {
			out.PlannerRevision = pgtype.Int4{}
		}
		out.Revision = next
	}
	if len(w.Planner) > 0 {
		out.PlannerRevision = next
	}
	return out
}

const (
	sectionFactory = "factory"
	sectionPlanner = "planner"
	sectionEvent   = "event"
)

func addStep(w *workflow.Workflow, section string, step workflow.Step) {
	switch section {
	case sectionPlanner:
		w.Planner = append(w.Planner, step)
	case sectionEvent:
		w.Events = append(w.Events, step)
	default:
		w.Steps = append(w.Steps, step)
	}
}

func head(h sqlc.CurrentWorkflowsRow) workflow.Workflow {
	w := workflow.Workflow{
		Ref:  workflow.Ref{Name: h.Workflow, Revision: int(h.Revision)},
		Hash: h.Hash, MaxFixRounds: int(h.MaxFixRounds), OnFailure: option.None[workflow.StepName](),
		Messages: workflow.StepName(h.Messages.String), PullRequest: pullRequest(h.PullRequest),
		Format: workflow.Format(h.Format),
	}
	if h.OnFailure.Valid {
		w.OnFailure = option.Some(workflow.StepName(h.OnFailure.String))
	}
	return w
}

func step(st sqlc.CurrentWorkflowStepsRow) workflow.Step {
	out := workflow.Step{
		Name: workflow.StepName(st.Name), Command: workflow.CommandKind(st.Command.String),
		Model: st.Model.String, Prompt: st.Prompt.String, Writes: st.Writes, Resumes: st.Resumes,
		Judges: workflow.Judges(st.Judges.String),
	}
	if st.Effort.Valid {
		out.Effort = option.Some(workflow.Effort(st.Effort.String))
	}
	if len(st.Tools) > 0 {
		out.Tools = st.Tools
	}
	return out
}

func addRoute(w *workflow.Workflow, r sqlc.CurrentWorkflowRoutesRow) {
	for _, steps := range [][]workflow.Step{w.Steps, w.Events} {
		i := slices.IndexFunc(steps, func(s workflow.Step) bool { return s.Name == workflow.StepName(r.Step) })
		if i < 0 {
			continue
		}
		steps[i].Routes = append(steps[i].Routes, workflow.Route{
			Verdict: workflow.Verdict(r.Verdict), Kind: workflow.RouteKind(r.Kind),
			Step: workflow.StepName(r.ToStep.String), Commits: r.Commits,
		})
	}
}

func (s *Store) Bind(ctx context.Context, level, target, workflow string) error {
	params := sqlc.UpsertBindingParams{Level: level, Target: target, Workflow: workflow}
	if err := s.q.UpsertBinding(ctx, params); err != nil {
		return fmt.Errorf("upsert binding: %w", err)
	}
	return nil
}

func (s *Store) Unbind(ctx context.Context, level, target string) (bool, error) {
	n, err := s.q.DeleteBinding(ctx, sqlc.DeleteBindingParams{Level: level, Target: target})
	if err != nil {
		return false, fmt.Errorf("delete binding: %w", err)
	}
	return n > 0, nil
}

func (s *Store) Bindings(ctx context.Context) ([]sqlc.Binding, error) {
	rows, err := s.q.Bindings(ctx)
	if err != nil {
		return nil, fmt.Errorf("select bindings: %w", err)
	}
	return rows, nil
}

func (s *Store) Current(ctx context.Context) (map[string]workflow.Workflow, error) {
	heads, err := s.q.CurrentWorkflows(ctx)
	if err != nil {
		return nil, fmt.Errorf("select workflows: %w", err)
	}
	steps, err := s.q.CurrentWorkflowSteps(ctx)
	if err != nil {
		return nil, fmt.Errorf("select workflow steps: %w", err)
	}
	out := make(map[string]workflow.Workflow, len(heads))
	for _, h := range heads {
		out[h.Workflow] = head(h)
	}
	for _, st := range steps {
		w := out[st.Workflow]
		addStep(&w, st.Section, step(st))
		out[st.Workflow] = w
	}
	routes, err := s.q.CurrentWorkflowRoutes(ctx)
	if err != nil {
		return nil, fmt.Errorf("select workflow routes: %w", err)
	}
	for _, r := range routes {
		w := out[r.Workflow]
		addRoute(&w, r)
		out[r.Workflow] = w
	}
	return out, nil
}

func (s *Store) CurrentPlanners(ctx context.Context) (map[string]workflow.Workflow, error) {
	rows, err := s.q.CurrentPlannerRefs(ctx)
	if err != nil {
		return nil, fmt.Errorf("select planners: %w", err)
	}
	refs := make([]workflow.Ref, len(rows))
	for i, r := range rows {
		refs[i] = workflow.Ref{Name: r.Name, Revision: int(r.Revision)}
	}
	revisions, err := s.Revisions(ctx, refs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]workflow.Workflow, len(revisions))
	for ref, w := range revisions {
		out[ref.Name] = w
	}
	return out, nil
}

func (s *Store) Revisions(ctx context.Context, refs []workflow.Ref) (map[workflow.Ref]workflow.Workflow, error) {
	if len(refs) == 0 {
		return map[workflow.Ref]workflow.Workflow{}, nil
	}
	type refRow struct {
		Name     string `json:"name"`
		Revision int    `json:"revision"`
	}
	rows := make([]refRow, len(refs))
	for i, r := range refs {
		rows[i] = refRow{Name: r.Name, Revision: r.Revision}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return nil, fmt.Errorf("encode workflow refs: %w", err)
	}
	heads, err := s.q.WorkflowRevisions(ctx, encoded)
	if err != nil {
		return nil, fmt.Errorf("select workflow revisions: %w", err)
	}
	steps, err := s.q.WorkflowRevisionSteps(ctx, encoded)
	if err != nil {
		return nil, fmt.Errorf("select workflow revision steps: %w", err)
	}
	out := make(map[workflow.Ref]workflow.Workflow, len(heads))
	for _, h := range heads {
		w := head(sqlc.CurrentWorkflowsRow(h))
		out[w.Ref] = w
	}
	for _, st := range steps {
		ref := workflow.Ref{Name: st.Workflow, Revision: int(st.Revision)}
		w := out[ref]
		addStep(&w, st.Section, step(sqlc.CurrentWorkflowStepsRow(st)))
		out[ref] = w
	}
	routes, err := s.q.WorkflowRevisionRoutes(ctx, encoded)
	if err != nil {
		return nil, fmt.Errorf("select workflow revision routes: %w", err)
	}
	for _, r := range routes {
		ref := workflow.Ref{Name: r.Workflow, Revision: int(r.Revision)}
		w := out[ref]
		addRoute(&w, sqlc.CurrentWorkflowRoutesRow(r))
		out[ref] = w
	}
	return out, nil
}
