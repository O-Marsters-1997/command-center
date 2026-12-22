package derive_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
)

const docV2 = `apiVersion: ccx/v2
kind: Workflow
name: w
factory:
  maxFixRounds: 2
  pullRequest: implement
  inputs:
    redCI: fix
    messages: implement
  steps:
    - name: implement
      resumes: true
      verdicts:
        - {name: done, to: check, commits: true}
        - {name: blocked, to: park}
    - name: check
      command: verify
      judges: commit
      verdicts:
        - {name: passed, to: done}
        - {name: failed, to: fix}
    - name: fix
      verdicts:
        - {name: fixed, to: check}
`

func TestParse_routes(t *testing.T) {
	t.Parallel()

	t.Run("steps, routes and inputs are built", func(t *testing.T) {
		t.Parallel()
		got, err := derive.Parse([]byte(docV2), nil)
		if err != nil {
			t.Fatalf("Parse() = %v", err)
		}
		if got.Format != workflow.FormatRoutes || got.Inputs != (workflow.Inputs{RedCI: "fix", Messages: "implement"}) {
			t.Errorf("Parse() = format %q, inputs %+v", got.Format, got.Inputs)
		}
		want := []workflow.Step{
			{Name: "implement", Resumes: true, Routes: []workflow.Route{
				{Verdict: "done", Kind: workflow.RouteStep, Step: "check", Commits: true},
				{Verdict: "blocked", Kind: workflow.RoutePark},
			}},
			{Name: "check", Command: workflow.CommandVerify, Judges: workflow.JudgesCommit, Routes: []workflow.Route{
				{Verdict: "passed", Kind: workflow.RouteDone},
				{Verdict: "failed", Kind: workflow.RouteStep, Step: "fix"},
			}},
			{Name: "fix", Routes: []workflow.Route{{Verdict: "fixed", Kind: workflow.RouteStep, Step: "check"}}},
		}
		if diff := cmp.Diff(want, got.Steps); diff != "" {
			t.Errorf("Parse().Steps mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("refusals name the step and the route", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name, old, new string
			want           []string
		}{
			{"unknown step", "to: fix}", "to: nope}", []string{"step check", "failed -> nope"}},
			{"unreached step", "redCI: fix", "redCI: check", nil},
			{
				"unreached cycle", "{name: fixed, to: check}",
				"{name: fixed, to: check}\n    - name: a\n      verdicts: [{name: ok, to: b}]\n" +
					"    - name: b\n      verdicts: [{name: ok, to: a}]",
				[]string{"step a"},
			},
			{"command missing failed", "        - {name: failed, to: fix}\n", "", []string{"step check", "passed -> done"}},
			{"command extra verdict", "to: fix}", "to: fix}\n        - {name: odd, to: park}", []string{"step check", "odd -> park"}},
			{
				"planner verdicts", "factory:", "planner:\n  steps:\n    - name: plan\n" +
					"      verdicts: [{name: ok, to: done}]\nfactory:",
				[]string{"planner step plan", "ok -> done"},
			},
			{"repeated verdict", "name: blocked", "name: done", []string{"step implement", "done -> park"}},
			{"no verdicts", "      verdicts:\n        - {name: fixed, to: check}\n", "", []string{"step fix"}},
			{"reserved step name", "name: implement\n", "name: park\n", []string{"step park"}},
			{"bad judges", "judges: commit", "judges: vibes", []string{"step check", "vibes"}},
			{"unknown input", "messages: implement", "messages: nope", []string{"inputs.messages", "nope"}},
			{"v1 field", "  pullRequest: implement\n", "  onFailure: fix\n", []string{"onFailure"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				doc := strings.Replace(docV2, tt.old, tt.new, 1)
				_, err := derive.Parse([]byte(doc), nil)
				if tt.want == nil {
					if err != nil {
						t.Errorf("Parse() = %v, want nil: fix is still reached by check's route", err)
					}
					return
				}
				if err == nil {
					t.Fatal("Parse() = nil error, want a refusal")
				}
				for _, part := range tt.want {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("Parse() = %q, want it to name %q", err, part)
					}
				}
			})
		}
	})
}
