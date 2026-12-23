package factory_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
)

func TestResolve(t *testing.T) {
	t.Parallel()
	heads := map[string]workflow.Workflow{
		"v0": {Ref: workflow.Ref{Name: "v0", Revision: 1}},
		"a":  {Ref: workflow.Ref{Name: "a", Revision: 2}},
		"b":  {Ref: workflow.Ref{Name: "b", Revision: 3}},
		"c":  {Ref: workflow.Ref{Name: "c", Revision: 4}},
	}
	all := []factory.Binding{
		{Level: factory.LevelDefault, Workflow: "a"},
		{Level: factory.LevelRepo, Target: "o/r", Workflow: "b"},
		{Level: factory.LevelProject, Target: "p", Workflow: "c"},
		{Level: factory.LevelFeature, Target: "f", Workflow: "a"},
	}
	subject := factory.Subject{Feature: "f", Project: "p", Repo: "o/r"}
	tests := []struct {
		name     string
		bindings []factory.Binding
		subject  factory.Subject
		want     factory.Resolution
	}{
		{
			"feature wins", all, subject,
			factory.Resolution{Workflow: heads["a"].Ref, Level: factory.LevelFeature},
		},
		{
			"project beats repo", all, factory.Subject{Project: "p", Repo: "o/r"},
			factory.Resolution{Workflow: heads["c"].Ref, Level: factory.LevelProject},
		},
		{
			"repo beats default", all, factory.Subject{Repo: "o/r"},
			factory.Resolution{Workflow: heads["b"].Ref, Level: factory.LevelRepo},
		},
		{
			"default binding", all, factory.Subject{Repo: "x/y"},
			factory.Resolution{Workflow: heads["a"].Ref, Level: factory.LevelDefault},
		},
		{
			"no binding falls back to v0", nil, subject,
			factory.Resolution{Workflow: heads["v0"].Ref, Level: factory.LevelDefault},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := factory.Resolve(tt.bindings, heads, tt.subject)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Resolve mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestModule_Bind(t *testing.T) {
	t.Parallel()
	m := open(t)
	if _, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(doc)}); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	yamlBinding := "apiVersion: ccx/v1\nkind: Binding\nlevel: project\ntarget: acme\nworkflow: w\n"
	applied, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(yamlBinding)})
	if err != nil || applied.Binding == nil {
		t.Fatalf("Apply(binding) = %+v, %v, want a binding", applied, err)
	}
	if err := m.Bind(t.Context(), factory.Binding{Level: factory.LevelRepo, Target: "o/r", Workflow: "w"}); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	v2 := "apiVersion: ccx/v2\nkind: Binding\nlevel: feature\ntarget: f\nfactory: w\n"
	applied, err = m.Apply(t.Context(), factory.ApplyInput{Document: []byte(v2)})
	if err != nil || applied.Binding == nil || applied.Binding.Workflow != "w" {
		t.Fatalf("Apply(v2 binding) = %+v, %v, want a binding of w", applied, err)
	}
	for _, refused := range []string{
		strings.Replace(v2, "factory: w", "workflow: w", 1),
		strings.Replace(yamlBinding, "workflow: w", "factory: w", 1),
	} {
		if _, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(refused)}); err == nil {
			t.Errorf("Apply(%q) = nil error, want the other format's key refused", refused)
		}
	}
	got, err := m.Resolve(t.Context(), []factory.Subject{{Project: "acme"}, {Repo: "o/r"}, {}})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	levels := []factory.Level{got[0].Level, got[1].Level, got[2].Level}
	want := []factory.Level{factory.LevelProject, factory.LevelRepo, factory.LevelDefault}
	if diff := cmp.Diff(want, levels); diff != "" {
		t.Errorf("Resolve levels mismatch (-want +got):\n%s", diff)
	}

	if err := m.Unbind(t.Context(), factory.LevelRepo, "o/r"); err != nil {
		t.Fatalf("Unbind: %v", err)
	}
	if err := m.Unbind(t.Context(), factory.LevelRepo, "o/r"); err == nil {
		t.Error("Unbind of a missing binding = nil error, want one")
	}
	if err := m.Bind(t.Context(), factory.Binding{Level: factory.LevelRepo, Target: "o/r", Workflow: "nope"}); err == nil {
		t.Error("Bind to an unknown workflow = nil error, want the foreign key refused")
	}
}
