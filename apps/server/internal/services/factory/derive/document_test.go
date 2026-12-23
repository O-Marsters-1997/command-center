package derive_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"gopkg.in/yaml.v3"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
)

const doc = `apiVersion: ccx/v1
kind: Workflow
name: w
factory:
  maxFixRounds: 2
  onFailure: fix
  messages: read
  steps:
    - name: setup
      command: setup
    - name: read
      model: haiku
      tools: [Read]
      prompt: prompts/read.md
      writes: true
      resumes: true
    - name: fix
      prompt: prompts/read.md
`

func TestParse(t *testing.T) {
	t.Parallel()

	prompts := map[string][]byte{"prompts/read.md": []byte("read it")}
	got, err := derive.Parse([]byte(doc), prompts)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := workflow.Workflow{
		Ref: workflow.Ref{Name: "w"}, Hash: got.Hash, MaxFixRounds: 2,
		OnFailure: option.Some(workflow.StepName("fix")), Messages: "read",
		Steps: []workflow.Step{
			{Name: "setup", Command: workflow.CommandSetup},
			{Name: "read", Model: "haiku", Tools: []string{"Read"}, Prompt: "read it", Writes: true, Resumes: true},
			{Name: "fix", Prompt: "read it"},
		},
	}
	optional := cmpopts.EquateComparable(option.Option[workflow.StepName]{}, option.Option[workflow.Effort]{})
	if diff := cmp.Diff(want, got, optional); diff != "" {
		t.Errorf("Parse mismatch (-want +got):\n%s", diff)
	}
	if got.Hash != "e1cb8080cf482372729a22528a3468d47a551775f093d0b4cfc4b9bdd3627e10" {
		t.Errorf("Parse hash = %q, want the hash ccx/v1 revisions are already stored under", got.Hash)
	}

	again, err := derive.Parse([]byte(doc), prompts)
	if err != nil || again.Hash != got.Hash {
		t.Errorf("Parse again = hash %q, %v, want %q", again.Hash, err, got.Hash)
	}
	changed, err := derive.Parse([]byte(doc), map[string][]byte{"prompts/read.md": []byte("read it twice")})
	if err != nil || changed.Hash == got.Hash {
		t.Errorf("Parse with a changed prompt = hash %q, %v, want a different hash", changed.Hash, err)
	}
}

func TestParse_plannerSteps(t *testing.T) {
	t.Parallel()
	prompts := map[string][]byte{"prompts/read.md": []byte("read it")}
	step := "    - name: plan\n      model: opus\n      tools: [Read, Write]\n      prompt: prompts/read.md\n"

	t.Run("steps are built and change the hash", func(t *testing.T) {
		t.Parallel()
		got, err := derive.Parse([]byte(doc+"planner:\n  steps:\n"+step), prompts)
		if err != nil {
			t.Fatalf("Parse() = %v", err)
		}
		want := []workflow.Step{{Name: "plan", Model: "opus", Tools: []string{"Read", "Write"}, Prompt: "read it"}}
		if diff := cmp.Diff(want, got.Planner, cmpopts.EquateComparable(option.Option[workflow.Effort]{})); diff != "" {
			t.Errorf("Parse().Planner mismatch (-want +got):\n%s", diff)
		}
		plain, err := derive.Parse([]byte(doc), prompts)
		if err != nil || plain.Hash == got.Hash {
			t.Errorf("Parse() without a planner = hash %q, %v, want a different hash", plain.Hash, err)
		}
	})

	for name, section := range map[string]string{
		"empty planner":        "planner:\n  steps: []\n",
		"repeated step":        "planner:\n  steps:\n" + step + step,
		"command planner step": "planner:\n  steps:\n    - name: plan\n      command: verify\n",
		"missing prompt file":  "planner:\n  steps:\n    - name: plan\n      prompt: nope.md\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := derive.Parse([]byte(doc+section), prompts); err == nil {
				t.Error("Parse() = nil error, want a refusal")
			}
		})
	}
}

func TestParse_planner(t *testing.T) {
	t.Parallel()

	withPlanner := doc + `planner:
  steps:
    - name: plan
      model: opus
      tools: [Read, Write]
      prompt: prompts/plan.md
      writes: true
`
	var d derive.Document
	dec := yaml.NewDecoder(strings.NewReader(withPlanner))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := derive.PlannerDoc{Steps: []derive.StepDoc{{
		Name: "plan", Model: "opus", Tools: []string{"Read", "Write"}, Prompt: "prompts/plan.md", Writes: true,
	}}}
	got, ok := d.Planner.Get()
	if !ok {
		t.Fatal("Planner = None, want Some")
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Planner mismatch (-want +got):\n%s", diff)
	}
}

func TestParse_invalid(t *testing.T) {
	t.Parallel()

	const head = "apiVersion: ccx/v1\nkind: Workflow\nname: w\n"
	tests := []struct {
		name string
		doc  string
	}{
		{"wrong version", "apiVersion: v2\nkind: Workflow\nname: w\nfactory:\n  steps: [{name: a}]\n"},
		{"no steps", head + "factory: {}\n"},
		{"unknown field", head + "factory:\n  steps: [{name: a}]\n  bogus: 1\n"},
		{"repeated step", head + "factory:\n  steps: [{name: a}, {name: a}]\n"},
		{"bad command", head + "factory:\n  steps: [{name: a, command: ship}]\n"},
		{"onFailure names no step", head + "factory:\n  onFailure: x\n  steps: [{name: a}]\n"},
		{"messages names no step", head + "factory:\n  messages: x\n  steps: [{name: a}]\n"},
		{"prompt not supplied", head + "factory:\n  steps: [{name: a, prompt: p.md}]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := derive.Parse([]byte(tt.doc), nil); err == nil {
				t.Error("Parse = nil error, want a refusal")
			}
		})
	}
}
