package factory_test

import (
	"fmt"
	"maps"
	"strings"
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
	if want := (factory.Applied{Name: "w", Revision: 1, Hash: first.Hash, Changed: true}); first != want {
		t.Errorf("first Apply = %+v, want %+v", first, want)
	}

	same, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(doc)})
	if err != nil {
		t.Fatalf("Apply again: %v", err)
	}
	if want := (factory.Applied{Name: "w", Revision: 1, Hash: first.Hash}); same != want {
		t.Errorf("unchanged Apply = %+v, want %+v and no new revision", same, want)
	}

	edited := "apiVersion: ccx/v1\nkind: Workflow\nname: w\nfactory:\n  maxFixRounds: 1\n  steps:\n" +
		"    - name: implement\n    - name: pr\n"
	next, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(edited)})
	if err != nil {
		t.Fatalf("Apply edited: %v", err)
	}
	if want := (factory.Applied{Name: "w", Revision: 2, Hash: next.Hash, Changed: true}); next != want {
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
kind: Factory
name: routed
maxFixRounds: 1
steps:
  - name: implement
    verdicts: [{name: done, to: check, commits: true}, {name: blocked, to: park}]
  - name: check
    command: verify
    judges: commit
    verdicts: [{name: passed, to: pr}, {name: failed, to: fix}]
  - name: fix
    judges: change
    verdicts: [{name: fixed, to: check}]
  - name: pr
    verdicts: [{name: written, to: done}]
events:
  conflicts: {prompt: p.md, verdicts: [{name: resolved, to: done, commits: true}]}
  redCI: {prompt: p.md, resumes: true, verdicts: [{name: fixed, to: check}]}
  reviewComments: {to: fix}
  messages: {to: implement}
`)
	prompts := map[string][]byte{"p.md": []byte("do it")}
	applied, err := m.Apply(t.Context(), factory.ApplyInput{Document: document, Prompts: prompts})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want, err := derive.Parse(document, prompts)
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

func TestModule_Apply_sharedName(t *testing.T) {
	t.Parallel()
	const (
		both = "apiVersion: ccx/v1\nkind: Workflow\nname: w\nfactory:\n  steps: [{name: implement}]\n" +
			"planner:\n  steps: [{name: plan}]\n"
		aFactory = "apiVersion: ccx/v2\nkind: Factory\nname: w\nsteps:\n" +
			"  - name: implement\n    verdicts: [{name: done, to: done}]\n"
		aPlanner = "apiVersion: ccx/v2\nkind: Planner\nname: w\nsteps: [{name: draft}]\n"
	)
	apply := func(t *testing.T, m *factory.Module, document string) int {
		t.Helper()
		applied, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(document)})
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
		return applied.Revision
	}
	heads := func(t *testing.T, m *factory.Module) (factoryRevision, plannerRevision int) {
		t.Helper()
		factories, err := m.Workflows(t.Context())
		if err != nil {
			t.Fatalf("Workflows: %v", err)
		}
		planners, err := m.Planners(t.Context())
		if err != nil {
			t.Fatalf("Planners: %v", err)
		}
		return factories["w"].Ref.Revision, planners["w"].Ref.Revision
	}

	tests := []struct {
		name                     string
		documents                []string
		revisions                []int
		wantFactory, wantPlanner int
	}{
		{
			"a factory and a planner each keep their own current revision",
			[]string{aFactory, aPlanner, aFactory, aPlanner},
			[]int{1, 2, 1, 2},
			1, 2,
		},
		{"a v1 document holds both", []string{both}, []int{1}, 1, 1},
		{"a v1 document may repeat a step name", []string{strings.Replace(both, "plan}", "implement}", 1)}, []int{1}, 1, 1},
		{"a v2 factory leaves the v1 planner", []string{both, aFactory}, []int{1, 2}, 2, 1},
		{
			"dropping a v1 planner section drops that planner",
			[]string{both, strings.Split(both, "planner:")[0]},
			[]int{1, 2},
			2, 0,
		},
		{"a planner name is not a factory", []string{aPlanner}, []int{1}, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := open(t)
			for i, document := range tt.documents {
				if got := apply(t, m, document); got != tt.revisions[i] {
					t.Errorf("apply %d = revision %d, want %d", i+1, got, tt.revisions[i])
				}
			}
			gotFactory, gotPlanner := heads(t, m)
			if gotFactory != tt.wantFactory || gotPlanner != tt.wantPlanner {
				t.Errorf("heads = factory r%d, planner r%d, want r%d, r%d",
					gotFactory, gotPlanner, tt.wantFactory, tt.wantPlanner)
			}
		})
	}
}

func TestModule_Apply_concurrent(t *testing.T) {
	t.Parallel()
	const appliers, rounds = 8, 10
	m := open(t)
	document := func(round int) factory.ApplyInput {
		return factory.ApplyInput{Document: []byte(
			fmt.Sprintf("apiVersion: ccx/v2\nkind: Planner\nname: w\nsteps: [{name: draft%d}]\n", round))}
	}
	if _, err := m.Apply(t.Context(), document(0)); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	type result struct {
		applied factory.Applied
		err     error
	}
	for round := 1; round <= rounds; round++ {
		results := make(chan result, appliers)
		for range appliers {
			go func() {
				applied, err := m.Apply(t.Context(), document(round))
				results <- result{applied, err}
			}()
		}
		changed := 0
		for range appliers {
			r := <-results
			if r.err != nil {
				t.Fatalf("round %d: Apply: %v", round, r.err)
			}
			if r.applied.Revision != round+1 {
				t.Errorf("round %d: Apply() revision = %d, want %d", round, r.applied.Revision, round+1)
			}
			if r.applied.Changed {
				changed++
			}
		}
		if changed != 1 {
			t.Fatalf("round %d: applies reporting a change = %d, want 1", round, changed)
		}
	}
}

func TestModule_Preview_plannerOverOldDocument(t *testing.T) {
	t.Parallel()
	const (
		old = "apiVersion: ccx/v1\nkind: Workflow\nname: w\nfactory:\n  steps: [{name: implement}]\n" +
			"planner:\n  steps: [{name: plan}]\n"
		next = "apiVersion: ccx/v2\nkind: Planner\nname: w\nsteps: [{name: plan}]\n"
	)
	m := open(t)
	if _, err := m.Apply(t.Context(), factory.ApplyInput{Document: []byte(old)}); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	got, err := m.Preview(t.Context(), factory.ApplyInput{Document: []byte(next)})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if !got.HasCurrent || len(got.Current.Steps) != 0 || len(got.Current.Planner) != 1 {
		t.Errorf("Preview().Current = %+v, want only the old document's planner", got.Current)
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
	planners, err := m.Planners(t.Context())
	if err != nil {
		t.Fatalf("Planners: %v", err)
	}
	maps.Copy(stored, planners)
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
