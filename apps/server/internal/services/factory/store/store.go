package store

import (
	"cmp"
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
	cur, err := q.CurrentWorkflowRevision(ctx, w.Ref.Name)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return 0, false, fmt.Errorf("select current revision: %w", err)
	case cur.Hash == w.Hash:
		return int(cur.Revision), false, nil
	}
	revision := int32(cur.Revision) + 1
	if err := q.UpsertWorkflow(ctx, sqlc.UpsertWorkflowParams{Name: w.Ref.Name, Revision: revision}); err != nil {
		return 0, false, fmt.Errorf("upsert workflow: %w", err)
	}
	err = q.InsertWorkflowRevision(ctx, sqlc.InsertWorkflowRevisionParams{
		Workflow: w.Ref.Name, Revision: revision, Hash: w.Hash, MaxFixRounds: int32(w.MaxFixRounds),
		OnFailure: text(string(w.OnFailure.UnwrapOr(""))), Messages: text(string(cmp.Or(w.Messages, w.Inputs.Messages))),
		PullRequest: text(string(w.PullRequest.UnwrapOr(""))), Source: source,
		CreatedAt: pgtype.Timestamptz{Time: now.UTC(), Valid: true},
		Format:    string(w.Format), RedCiStep: text(string(w.Inputs.RedCI)),
		ReviewCommentsStep: text(string(w.Inputs.ReviewComments)), ConflictsStep: text(string(w.Inputs.Conflicts)),
	})
	if err != nil {
		return 0, false, fmt.Errorf("insert revision: %w", err)
	}
	for section, steps := range map[string][]workflow.Step{sectionFactory: w.Steps, sectionPlanner: w.Planner} {
		for i, st := range steps {
			tools := st.Tools
			if tools == nil {
				tools = []string{}
			}
			err := q.InsertWorkflowStep(ctx, sqlc.InsertWorkflowStepParams{
				Workflow: w.Ref.Name, Revision: revision, Section: section, Position: int32(i), Name: string(st.Name),
				Command: text(string(st.Command)), Model: text(st.Model), Tools: tools, Prompt: text(st.Prompt),
				Writes: st.Writes, Resumes: st.Resumes, Judges: text(string(st.Judges)),
			})
			if err != nil {
				return 0, false, fmt.Errorf("insert %s step %s: %w", section, st.Name, err)
			}
		}
	}
	for _, st := range w.Steps {
		for i, r := range st.Routes {
			err := q.InsertWorkflowRoute(ctx, sqlc.InsertWorkflowRouteParams{
				Workflow: w.Ref.Name, Revision: revision, Step: string(st.Name), Position: int32(i),
				Verdict: string(r.Verdict), Kind: string(r.Kind), ToStep: text(string(r.Step)), Commits: r.Commits,
			})
			if err != nil {
				return 0, false, fmt.Errorf("insert step %s route %s: %w", st.Name, r.Verdict, err)
			}
		}
	}
	return int(revision), true, nil
}

const (
	sectionFactory = "factory"
	sectionPlanner = "planner"
)

func addStep(w *workflow.Workflow, section string, step workflow.Step) {
	if section == sectionPlanner {
		w.Planner = append(w.Planner, step)
		return
	}
	w.Steps = append(w.Steps, step)
}

type headRow struct {
	hash                                     string
	maxFixRounds                             int32
	onFailure, messages, pullRequest         pgtype.Text
	format                                   string
	redCIStep, reviewCommentsStep, conflicts pgtype.Text
}

func head(ref workflow.Ref, h headRow) workflow.Workflow {
	w := workflow.Workflow{
		Ref: ref, Hash: h.hash, MaxFixRounds: int(h.maxFixRounds), OnFailure: option.None[workflow.StepName](),
		Messages: workflow.StepName(h.messages.String), PullRequest: pullRequest(h.pullRequest),
		Format: workflow.Format(h.format),
	}
	if h.onFailure.Valid {
		w.OnFailure = option.Some(workflow.StepName(h.onFailure.String))
	}
	if w.Format == workflow.FormatRoutes {
		w.Inputs = workflow.Inputs{
			RedCI:          workflow.StepName(h.redCIStep.String),
			ReviewComments: workflow.StepName(h.reviewCommentsStep.String),
			Conflicts:      workflow.StepName(h.conflicts.String),
			Messages:       w.Messages,
		}
		w.Messages = ""
	}
	return w
}

func step(st sqlc.CurrentWorkflowStepsRow) workflow.Step {
	out := workflow.Step{
		Name: workflow.StepName(st.Name), Command: workflow.CommandKind(st.Command.String),
		Model: st.Model.String, Prompt: st.Prompt.String, Writes: st.Writes, Resumes: st.Resumes,
		Judges: workflow.Judges(st.Judges.String),
	}
	if len(st.Tools) > 0 {
		out.Tools = st.Tools
	}
	return out
}

func addRoute(w *workflow.Workflow, step string, r sqlc.CurrentWorkflowRoutesRow) {
	i := slices.IndexFunc(w.Steps, func(s workflow.Step) bool { return s.Name == workflow.StepName(step) })
	if i < 0 {
		return
	}
	w.Steps[i].Routes = append(w.Steps[i].Routes, workflow.Route{
		Verdict: workflow.Verdict(r.Verdict), Kind: workflow.RouteKind(r.Kind),
		Step: workflow.StepName(r.ToStep.String), Commits: r.Commits,
	})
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
		ref := workflow.Ref{Name: h.Name, Revision: int(h.Revision)}
		out[h.Name] = head(ref, headRow{
			hash: h.Hash, maxFixRounds: h.MaxFixRounds, onFailure: h.OnFailure, messages: h.Messages,
			pullRequest: h.PullRequest, format: h.Format, redCIStep: h.RedCiStep,
			reviewCommentsStep: h.ReviewCommentsStep, conflicts: h.ConflictsStep,
		})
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
		addRoute(&w, r.Step, r)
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
		ref := workflow.Ref{Name: h.Workflow, Revision: int(h.Revision)}
		out[ref] = head(ref, headRow{
			hash: h.Hash, maxFixRounds: h.MaxFixRounds, onFailure: h.OnFailure, messages: h.Messages,
			pullRequest: h.PullRequest, format: h.Format, redCIStep: h.RedCiStep,
			reviewCommentsStep: h.ReviewCommentsStep, conflicts: h.ConflictsStep,
		})
	}
	for _, st := range steps {
		ref := workflow.Ref{Name: st.Workflow, Revision: int(st.Revision)}
		w := out[ref]
		addStep(&w, st.Section, step(sqlc.CurrentWorkflowStepsRow{
			Workflow: st.Workflow, Section: st.Section, Name: st.Name, Command: st.Command, Model: st.Model,
			Tools: st.Tools, Prompt: st.Prompt, Writes: st.Writes, Resumes: st.Resumes, Judges: st.Judges,
		}))
		out[ref] = w
	}
	routes, err := s.q.WorkflowRevisionRoutes(ctx, encoded)
	if err != nil {
		return nil, fmt.Errorf("select workflow revision routes: %w", err)
	}
	for _, r := range routes {
		w := out[workflow.Ref{Name: r.Workflow, Revision: int(r.Revision)}]
		addRoute(&w, r.Step, sqlc.CurrentWorkflowRoutesRow{
			Workflow: r.Workflow, Step: r.Step, Verdict: r.Verdict, Kind: r.Kind, ToStep: r.ToStep, Commits: r.Commits,
		})
	}
	return out, nil
}
