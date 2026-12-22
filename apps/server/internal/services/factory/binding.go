package factory

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
)

type Level string

const (
	LevelFeature Level = "feature"
	LevelProject Level = "project"
	LevelRepo    Level = "repo"
	LevelDefault Level = "default"
)

type Binding struct {
	Level    Level  `json:"level"`
	Target   string `json:"target"`
	Workflow string `json:"workflow"`
}

type Resolution struct {
	Workflow workflow.Ref
	Level    Level
}

type Subject struct {
	Feature string
	Project string
	Repo    string
}

const bindingKind = "Binding"

type bindingDoc struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Level      string `yaml:"level"`
	Target     string `yaml:"target"`
	Workflow   string `yaml:"workflow"`
	Factory    string `yaml:"factory"`
}

func sniffKind(doc []byte) string {
	var k struct {
		Kind string `yaml:"kind"`
	}
	if err := yaml.NewDecoder(bytes.NewReader(doc)).Decode(&k); err != nil && !errors.Is(err, io.EOF) {
		return ""
	}
	return k.Kind
}

func ParseBinding(doc []byte) (Binding, error) {
	var d bindingDoc
	dec := yaml.NewDecoder(bytes.NewReader(doc))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil && !errors.Is(err, io.EOF) {
		return Binding{}, fmt.Errorf("decode binding document: %w", err)
	}
	if d.Kind != bindingKind {
		return Binding{}, fmt.Errorf("binding document wants kind %s", bindingKind)
	}
	name, other := d.Factory, d.Workflow
	switch d.APIVersion {
	case string(workflow.FormatRoutes):
	case derive.APIVersion:
		name, other = d.Workflow, d.Factory
	default:
		return Binding{}, fmt.Errorf("binding document wants apiVersion %s", workflow.FormatRoutes)
	}
	if other != "" {
		return Binding{}, fmt.Errorf("a %s binding names its factory with factory, %s with workflow",
			workflow.FormatRoutes, derive.APIVersion)
	}
	return NewBinding(Level(d.Level), d.Target, name)
}

func checkScope(level Level, target string) error {
	switch level {
	case LevelFeature, LevelProject, LevelRepo:
		if target == "" {
			return apperr.Invalid(fmt.Sprintf("binding at level %s needs a target", level))
		}
	case LevelDefault:
		if target != "" {
			return apperr.Invalid("the default binding takes no target")
		}
	default:
		return apperr.Invalid(fmt.Sprintf("unknown binding level %q, want feature, project, repo or default", level))
	}
	return nil
}

func NewBinding(level Level, target, workflowName string) (Binding, error) {
	if err := checkScope(level, target); err != nil {
		return Binding{}, err
	}
	if strings.TrimSpace(workflowName) == "" {
		return Binding{}, apperr.Invalid("binding needs a workflow")
	}
	return Binding{Level: level, Target: target, Workflow: workflowName}, nil
}

func Resolve(bindings []Binding, heads map[string]workflow.Workflow, s Subject) (Resolution, error) {
	for _, want := range []Binding{
		{Level: LevelFeature, Target: s.Feature}, {Level: LevelProject, Target: s.Project},
		{Level: LevelRepo, Target: s.Repo}, {Level: LevelDefault},
	} {
		if want.Level != LevelDefault && want.Target == "" {
			continue
		}
		for _, b := range bindings {
			if b.Level == want.Level && b.Target == want.Target {
				return resolution(heads, b.Workflow, b.Level)
			}
		}
	}
	return resolution(heads, config.DefaultWorkflow, LevelDefault)
}

func resolution(heads map[string]workflow.Workflow, name string, level Level) (Resolution, error) {
	w, ok := heads[name]
	if !ok {
		return Resolution{}, fmt.Errorf("workflow %q is not registered", name)
	}
	return Resolution{Workflow: w.Ref, Level: level}, nil
}

func (m *Module) Bind(ctx context.Context, b Binding) error {
	b, err := NewBinding(b.Level, b.Target, b.Workflow)
	if err != nil {
		return err
	}
	heads, err := m.Workflows(ctx)
	if err != nil {
		return err
	}
	if _, ok := heads[b.Workflow]; !ok {
		return apperr.Invalid(fmt.Sprintf("factory %q is not registered", b.Workflow))
	}
	if err := m.store.Bind(ctx, string(b.Level), b.Target, b.Workflow); err != nil {
		return fmt.Errorf("bind %s %q to %s: %w", b.Level, b.Target, b.Workflow, err)
	}
	return nil
}

func (m *Module) Unbind(ctx context.Context, level Level, target string) error {
	if level == LevelDefault {
		return apperr.Invalid("the default binding cannot be unbound, bind another workflow instead")
	}
	if err := checkScope(level, target); err != nil {
		return err
	}
	removed, err := m.store.Unbind(ctx, string(level), target)
	if err != nil {
		return fmt.Errorf("unbind %s %q: %w", level, target, err)
	}
	if !removed {
		return apperr.NotFound(fmt.Sprintf("no %s binding for %q", level, target))
	}
	return nil
}

func (m *Module) Bindings(ctx context.Context) ([]Binding, error) {
	rows, err := m.store.Bindings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read bindings: %w", err)
	}
	bs := make([]Binding, len(rows))
	for i, r := range rows {
		bs[i] = Binding{Level: Level(r.Level), Target: r.Target, Workflow: r.Workflow}
	}
	return bs, nil
}

func (m *Module) Resolve(ctx context.Context, subjects []Subject) ([]Resolution, error) {
	bs, err := m.Bindings(ctx)
	if err != nil {
		return nil, err
	}
	heads, err := m.Workflows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Resolution, len(subjects))
	for i, s := range subjects {
		if out[i], err = Resolve(bs, heads, s); err != nil {
			return nil, err
		}
	}
	return out, nil
}
