package factory

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/store/sqlc"
)

type ApplyInput struct {
	Document []byte            `json:"document"`
	Prompts  map[string][]byte `json:"prompts"`
}

type Applied struct {
	Name     string
	Revision int
	Hash     string
	Changed  bool
	Binding  *Binding
}

type Previewed struct {
	Next       workflow.Workflow
	Current    workflow.Workflow
	HasCurrent bool
}

type Store interface {
	Apply(ctx context.Context, w workflow.Workflow, source string, now time.Time) (revision int, changed bool, err error)
	Current(ctx context.Context) (map[string]workflow.Workflow, error)
	CurrentPlanners(ctx context.Context) (map[string]workflow.Workflow, error)
	Revisions(ctx context.Context, refs []workflow.Ref) (map[workflow.Ref]workflow.Workflow, error)
	Bind(ctx context.Context, level, target, workflow string) error
	Unbind(ctx context.Context, level, target string) (removed bool, err error)
	Bindings(ctx context.Context) ([]sqlc.Binding, error)
}

type Module struct {
	store Store
	now   func() time.Time
}

func New(pool *pgxpool.Pool, now func() time.Time) *Module { return Build(store.New(pool), now) }

func Build(st Store, now func() time.Time) *Module { return &Module{store: st, now: now} }

func (m *Module) Apply(ctx context.Context, in ApplyInput) (Applied, error) {
	if sniffKind(in.Document) == bindingKind {
		b, err := ParseBinding(in.Document)
		if err != nil {
			return Applied{}, err
		}
		if err := m.Bind(ctx, b); err != nil {
			return Applied{}, err
		}
		return Applied{Name: b.Workflow, Binding: &b}, nil
	}
	w, err := derive.Parse(in.Document, in.Prompts)
	if err != nil {
		return Applied{}, fmt.Errorf("parse workflow: %w", err)
	}
	rev, changed, err := m.store.Apply(ctx, w, string(in.Document), m.now())
	if err != nil {
		return Applied{}, fmt.Errorf("apply workflow %s: %w", w.Ref.Name, err)
	}
	return Applied{Name: w.Ref.Name, Revision: rev, Hash: w.Hash, Changed: changed}, nil
}

func (m *Module) Preview(ctx context.Context, in ApplyInput) (Previewed, error) {
	next, err := derive.Parse(in.Document, in.Prompts)
	if err != nil {
		return Previewed{}, fmt.Errorf("parse workflow: %w", err)
	}
	isPlanner := len(next.Steps) == 0
	read := m.Workflows
	if isPlanner {
		read = m.Planners
	}
	all, err := read(ctx)
	if err != nil {
		return Previewed{}, err
	}
	current, ok := all[next.Ref.Name]
	if isPlanner {
		current = workflow.Workflow{Ref: current.Ref, Hash: current.Hash, Planner: current.Planner}
	}
	return Previewed{Next: next, Current: current, HasCurrent: ok}, nil
}

func (m *Module) ApplyBuiltins(ctx context.Context) error {
	inputs, err := builtinInputs()
	if err != nil {
		return err
	}
	for _, in := range inputs {
		if _, err := m.Apply(ctx, in); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) Workflows(ctx context.Context) (map[string]workflow.Workflow, error) {
	ws, err := m.store.Current(ctx)
	if err != nil {
		return nil, fmt.Errorf("read workflows: %w", err)
	}
	return ws, nil
}

func (m *Module) Planners(ctx context.Context) (map[string]workflow.Workflow, error) {
	ps, err := m.store.CurrentPlanners(ctx)
	if err != nil {
		return nil, fmt.Errorf("read planners: %w", err)
	}
	return ps, nil
}

func (m *Module) Revisions(ctx context.Context, refs []workflow.Ref) (map[workflow.Ref]workflow.Workflow, error) {
	ws, err := m.store.Revisions(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("read workflow revisions: %w", err)
	}
	return ws, nil
}

func (m *Module) List(ctx context.Context) ([]workflow.Workflow, error) {
	ws, err := m.Workflows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]workflow.Workflow, 0, len(ws))
	for _, w := range ws {
		out = append(out, w)
	}
	slices.SortFunc(out, func(a, b workflow.Workflow) int { return strings.Compare(a.Ref.Name, b.Ref.Name) })
	return out, nil
}
