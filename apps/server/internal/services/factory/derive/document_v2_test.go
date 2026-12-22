package derive_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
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
		if diff := cmp.Diff(want, got.Steps, cmpopts.EquateComparable(option.Option[workflow.Effort]{})); diff != "" {
			t.Errorf("Parse().Steps mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a step only a route reaches is not refused", func(t *testing.T) {
		t.Parallel()
		if _, err := derive.Parse([]byte(strings.Replace(docV2, "redCI: fix", "redCI: check", 1)), nil); err != nil {
			t.Errorf("Parse() = %v, want nil", err)
		}
	})

	t.Run("a step refusal names the step and the route", func(t *testing.T) {
		t.Parallel()
		planner := "planner:\n  steps:\n    - name: plan\n      verdicts: [{name: ok, to: done}]\nfactory:"
		cycle := "{name: fixed, to: check}\n    - name: a\n      verdicts: [{name: ok, to: b}]\n" +
			"    - name: b\n      verdicts: [{name: ok, to: a}]"
		tests := []struct {
			name, old, new, step, route string
		}{
			{"unknown step", "to: fix}", "to: nope}", "check", "failed -> nope"},
			{"unreached cycle", "{name: fixed, to: check}", cycle, "a", ""},
			{"command missing failed", "        - {name: failed, to: fix}\n", "", "check", "passed -> done"},
			{
				"command extra verdict", "to: fix}", "to: fix}\n        - {name: odd, to: park}",
				"check", "passed -> done, failed -> fix, odd -> park",
			},
			{"planner verdicts", "factory:", planner, "plan", "ok -> done"},
			{"repeated verdict", "name: blocked", "name: done", "implement", "done -> park"},
			{"no verdicts", "      verdicts:\n        - {name: fixed, to: check}\n", "", "fix", ""},
			{"reserved step name", "name: implement\n", "name: park\n", "park", ""},
			{"bad judges", "judges: commit", "judges: vibes", "check", ""},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				_, err := derive.Parse([]byte(strings.Replace(docV2, tt.old, tt.new, 1)), nil)
				var refused *derive.RouteError
				if !errors.As(err, &refused) {
					t.Fatalf("Parse() = %v, want a *RouteError", err)
				}
				if refused.Step != tt.step || refused.Route != tt.route {
					t.Errorf("Parse() names step %q, route %q, want %q, %q", refused.Step, refused.Route, tt.step, tt.route)
				}
			})
		}
	})

	t.Run("other invalid documents are refused", func(t *testing.T) {
		t.Parallel()
		tests := []struct{ name, old, new string }{
			{"unknown input", "messages: implement", "messages: nope"},
			{"unknown pull request step", "pullRequest: implement", "pullRequest: nope"},
			{"v1 field", "  pullRequest: implement\n", "  onFailure: fix\n"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if _, err := derive.Parse([]byte(strings.Replace(docV2, tt.old, tt.new, 1)), nil); err == nil {
					t.Error("Parse() = nil error, want a refusal")
				}
			})
		}
	})
}
