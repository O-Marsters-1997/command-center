package factory_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
)

const doc = "apiVersion: ccx/v1\nkind: Workflow\nname: w\nfactory:\n  steps:\n    - name: implement\n"

func open(t *testing.T) *factory.Module {
	t.Helper()
	return factory.New(cctest.Pool(cctest.Store(t)), time.Now)
}

func TestModule_Preview(t *testing.T) {
	t.Parallel()
	m := open(t)

	got, err := m.Preview(t.Context(), factory.ApplyInput{Document: []byte(doc)})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if got.HasCurrent || got.Next.Ref.Name != "w" {
		t.Errorf("Preview = %+v, want a new workflow w", got)
	}
	all, err := m.Workflows(t.Context())
	if err != nil {
		t.Fatalf("Workflows: %v", err)
	}
	if _, stored := all["w"]; stored {
		t.Error("Preview stored workflow w, want nothing written")
	}

	if _, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(doc)}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got, err = m.Preview(t.Context(), factory.ApplyInput{Document: []byte(doc)})
	if err != nil {
		t.Fatalf("Preview applied: %v", err)
	}
	if !got.HasCurrent || got.Current.Ref.Revision != 1 {
		t.Errorf("Preview of applied = %+v, want current revision 1", got)
	}

	if _, err := m.Preview(t.Context(), factory.ApplyInput{Document: []byte("kind: Nope")}); err == nil {
		t.Error("Preview(invalid) = nil error, want validation error")
	}
}

func TestModule_Apply(t *testing.T) {
	t.Parallel()
	m := open(t)

	first, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(doc)})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if want := (factory.Applied{Name: "w", Revision: 1, Changed: true}); first != want {
		t.Errorf("first Apply = %+v, want %+v", first, want)
	}

	same, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(doc)})
	if err != nil {
		t.Fatalf("Apply again: %v", err)
	}
	if want := (factory.Applied{Name: "w", Revision: 1}); same != want {
		t.Errorf("unchanged Apply = %+v, want %+v and no new revision", same, want)
	}

	edited := "apiVersion: ccx/v1\nkind: Workflow\nname: w\nfactory:\n  maxFixRounds: 1\n  steps:\n" +
		"    - name: implement\n    - name: pr\n"
	next, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(edited)})
	if err != nil {
		t.Fatalf("Apply edited: %v", err)
	}
	if want := (factory.Applied{Name: "w", Revision: 2, Changed: true}); next != want {
		t.Errorf("edited Apply = %+v, want %+v", next, want)
	}

	got, err := m.Workflows(t.Context())
	if err != nil {
		t.Fatalf("Workflows: %v", err)
	}
	w := got["w"]
	if w.Ref.Revision != 2 || w.MaxFixRounds != 1 || len(w.Steps) != 2 {
		t.Errorf("Workflows()[w] = %+v, want revision 2, one fix round and two steps", w)
	}
}

func TestModule_Apply_messagesAndResumes(t *testing.T) {
	t.Parallel()
	m := open(t)
	document := "apiVersion: ccx/v1\nkind: Workflow\nname: w\nfactory:\n  messages: implement\n  steps:\n" +
		"    - name: implement\n      resumes: true\n    - name: pr\n"
	if _, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(document)}); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	got, err := m.Workflows(t.Context())
	if err != nil {
		t.Fatalf("Workflows: %v", err)
	}
	w := got["w"]
	if w.Messages != "implement" || !w.Steps[0].Resumes || w.Steps[1].Resumes {
		t.Errorf("Workflows()[w] = messages %q, steps %+v, want messages implement and only implement resuming",
			w.Messages, w.Steps)
	}
}

func TestModule_Apply_routes(t *testing.T) {
	t.Parallel()
	m := open(t)
	document := []byte(`apiVersion: ccx/v2
kind: Workflow
name: routed
factory:
  inputs: {redCI: fix, reviewComments: fix, conflicts: fix, messages: implement}
  steps:
    - name: implement
      verdicts: [{name: done, to: check, commits: true}, {name: blocked, to: park}]
    - name: check
      command: verify
      judges: commit
      verdicts: [{name: passed, to: done}, {name: failed, to: fix}]
    - name: fix
      judges: change
      verdicts: [{name: fixed, to: check}]
`)
	applied, err := m.Apply(t.Context(), factory.ApplyInput{Document: document})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want, err := derive.Parse(document, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	ref := workflow.Ref{Name: "routed", Revision: applied.Revision}
	want.Ref = ref

	current, err := m.Workflows(t.Context())
	if err != nil {
		t.Fatalf("Workflows: %v", err)
	}
	revisions, err := m.Revisions(t.Context(), []workflow.Ref{ref})
	if err != nil {
		t.Fatalf("Revisions: %v", err)
	}
	optional := cmpopts.EquateComparable(option.Option[workflow.StepName]{}, option.Option[workflow.Effort]{})
	for read, got := range map[string]workflow.Workflow{"Workflows": current["routed"], "Revisions": revisions[ref]} {
		if diff := cmp.Diff(want, got, optional); diff != "" {
			t.Errorf("%s mismatch (-want +got):\n%s", read, diff)
		}
	}
}

func TestModule_Apply_invalid(t *testing.T) {
	t.Parallel()
	m := open(t)
	before, err := m.Workflows(t.Context())
	if err != nil {
		t.Fatalf("Workflows: %v", err)
	}

	if _, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte("kind: Nope")}); err == nil {
		t.Error("Apply of an invalid document succeeded, want an error")
	}
	got, err := m.Workflows(t.Context())
	if err != nil || len(got) != len(before) {
		t.Errorf("Workflows after a refused apply = %d, %v, want the %d seeded", len(got), err, len(before))
	}
}

func TestModule_ApplyBuiltins(t *testing.T) {
	t.Parallel()
	m := open(t)

	for range 2 {
		if err := m.ApplyBuiltins(t.Context()); err != nil {
			t.Fatalf("ApplyBuiltins: %v", err)
		}
	}
	stored, err := m.Workflows(t.Context())
	if err != nil {
		t.Fatalf("Workflows: %v", err)
	}
	builtin, err := factory.Builtin()
	if err != nil {
		t.Fatalf("Builtin: %v", err)
	}
	optional := cmpopts.EquateComparable(option.Option[workflow.StepName]{}, option.Option[workflow.Effort]{})
	if diff := cmp.Diff(builtin, stored, optional); diff != "" {
		t.Errorf("stored builtins differ from the embedded YAML (-want +got):\n%s", diff)
	}
	if v0 := stored["v0"]; len(v0.Steps) != 2 || v0.Steps[0].Name != "implement" || v0.Steps[1].Command != "verify" {
		t.Errorf("stored v0 = %+v, want an implement step then a verify check", v0)
	}
	if v1 := stored["v1"]; len(v1.Steps) != 7 || v1.MaxFixRounds != 2 || v1.Steps[0].Command != "setup" {
		t.Errorf("stored v1 = %+v, want seven steps, two fix rounds and a setup command", v1)
	}
}
