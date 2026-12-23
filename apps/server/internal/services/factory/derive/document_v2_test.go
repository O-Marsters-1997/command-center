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

const factoryDoc = `apiVersion: ccx/v2
kind: Factory
name: v1
maxFixRounds: 2

steps:
  - name: setup
    command: setup
    verdicts:
      - {name: passed, to: read}
      - {name: failed, to: park}
  - name: read
    model: haiku
    tools: [Read, Grep, Glob]
    prompt: v1/read.md
    verdicts:
      - {name: done, to: implement}
  - name: implement
    model: sonnet
    tools: [Read, Edit, Write, Bash]
    prompt: v1/implement.md
    resumes: true
    verdicts:
      - {name: done, to: check, commits: true}
      - {name: answered, to: done}
      - {name: blocked, to: park}
  - name: check
    command: verify
    judges: commit
    verdicts:
      - {name: passed, to: review}
      - {name: failed, to: fix}
  - name: review
    model: sonnet
    tools: [Read, Grep, Glob]
    prompt: v1/review.md
    judges: change
    verdicts:
      - {name: clean, to: pr}
      - {name: findings, to: fix}
  - name: fix
    model: sonnet
    tools: [Read, Edit, Bash]
    prompt: v1/fix.md
    verdicts:
      - {name: fixed, to: check, commits: true}
      - {name: blocked, to: park}
  - name: pr
    model: haiku
    tools: [Read]
    prompt: v1/pr.md
    verdicts:
      - {name: written, to: done}

events:
  conflicts:
    model: sonnet
    tools: [Read, Edit, Bash]
    prompt: v1/fix-conflicts.md
    verdicts:
      - {name: resolved, to: done, commits: true}
      - {name: blocked, to: park}
  redCI:
    model: sonnet
    tools: [Read, Edit, Bash]
    prompt: v1/fix-ci.md
    verdicts:
      - {name: fixed, to: done, commits: true}
      - {name: blocked, to: park}
  reviewComments:
    model: sonnet
    tools: [Read, Edit, Bash]
    prompt: v1/address-comments.md
    verdicts:
      - {name: addressed, to: review, commits: true}
      - {name: answered, to: done}
  messages: {to: implement}
`

const plannerDoc = `apiVersion: ccx/v2
kind: Planner
name: planner
steps:
  - name: to-plan
    model: opus
    tools: [Read, Grep, Glob, Write]
    prompt: planner/to-plan.md
  - name: to-tickets
    model: sonnet
    tools: [Read, Write]
    prompt: planner/to-tickets.md
`

func routedPrompts() map[string][]byte {
	prompts := map[string][]byte{}
	for _, name := range []string{
		"v1/read.md", "v1/implement.md", "v1/review.md", "v1/fix.md", "v1/pr.md", "v1/fix-conflicts.md",
		"v1/fix-ci.md", "v1/address-comments.md", "planner/to-plan.md", "planner/to-tickets.md",
	} {
		prompts[name] = []byte(name)
	}
	return prompts
}

func TestParse_factory(t *testing.T) {
	t.Parallel()

	t.Run("steps, events and the pr step are built", func(t *testing.T) {
		t.Parallel()
		got, err := derive.Parse([]byte(factoryDoc), routedPrompts())
		if err != nil {
			t.Fatalf("Parse() = %v", err)
		}
		if got.Format != workflow.FormatRoutes || got.MaxFixRounds != 2 || len(got.Steps) != 7 || len(got.Planner) != 0 {
			t.Errorf("Parse() = format %q, %d fix rounds, %d steps, %d planner steps",
				got.Format, got.MaxFixRounds, len(got.Steps), len(got.Planner))
		}
		if diff := cmp.Diff(option.Some(workflow.StepName("pr")), got.PullRequest,
			cmpopts.EquateComparable(option.Option[workflow.StepName]{})); diff != "" {
			t.Errorf("Parse().PullRequest mismatch (-want +got):\n%s", diff)
		}
		wantImplement := []workflow.Route{
			{Verdict: "done", Kind: workflow.RouteStep, Step: "check", Commits: true},
			{Verdict: "answered", Kind: workflow.RouteDone},
			{Verdict: "blocked", Kind: workflow.RoutePark},
		}
		if diff := cmp.Diff(wantImplement, got.Steps[2].Routes); diff != "" {
			t.Errorf("implement routes mismatch (-want +got):\n%s", diff)
		}
		sonnet := []string{"Read", "Edit", "Bash"}
		wantEvents := []workflow.Step{
			{
				Name: workflow.EventConflicts, Model: "sonnet", Tools: sonnet, Prompt: "v1/fix-conflicts.md",
				Routes: []workflow.Route{
					{Verdict: "resolved", Kind: workflow.RouteDone, Commits: true},
					{Verdict: "blocked", Kind: workflow.RoutePark},
				},
			},
			{
				Name: workflow.EventRedCI, Model: "sonnet", Tools: sonnet, Prompt: "v1/fix-ci.md",
				Routes: []workflow.Route{
					{Verdict: "fixed", Kind: workflow.RouteDone, Commits: true},
					{Verdict: "blocked", Kind: workflow.RoutePark},
				},
			},
			{
				Name: workflow.EventReviewComments, Model: "sonnet", Tools: sonnet, Prompt: "v1/address-comments.md",
				Routes: []workflow.Route{
					{Verdict: "addressed", Kind: workflow.RouteStep, Step: "review", Commits: true},
					{Verdict: "answered", Kind: workflow.RouteDone},
				},
			},
			{Name: workflow.EventMessages, Routes: []workflow.Route{{Kind: workflow.RouteStep, Step: "implement"}}},
		}
		noEffort := cmpopts.EquateComparable(option.Option[workflow.Effort]{})
		if diff := cmp.Diff(wantEvents, got.Events, noEffort); diff != "" {
			t.Errorf("Parse().Events mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("steps and events carry their effort", func(t *testing.T) {
		t.Parallel()
		doc := strings.Replace(factoryDoc, "model: haiku\n", "model: haiku\n    effort: low\n", 1)
		doc = strings.Replace(doc, "prompt: v1/fix-ci.md\n", "prompt: v1/fix-ci.md\n    effort: max\n", 1)
		got, err := derive.Parse([]byte(doc), routedPrompts())
		if err != nil {
			t.Fatalf("Parse() = %v", err)
		}
		if e := got.Steps[1].Effort.UnwrapOr(""); e != workflow.EffortLow {
			t.Errorf("Parse() read effort = %q, want low", e)
		}
		if e := got.Events[1].Effort.UnwrapOr(""); e != workflow.EffortMax {
			t.Errorf("Parse() redCI effort = %q, want max", e)
		}
	})

	t.Run("events and the pr step are optional", func(t *testing.T) {
		t.Parallel()
		got, err := derive.Parse([]byte("apiVersion: ccx/v2\nkind: Factory\nname: w\nsteps:\n"+
			"  - name: implement\n    verdicts: [{name: done, to: done}]\n"), nil)
		if err != nil {
			t.Fatalf("Parse() = %v", err)
		}
		if got.PullRequest.IsSome() || len(got.Events) != 0 {
			t.Errorf("Parse() = pull request %v, events %v, want neither", got.PullRequest, got.Events)
		}
	})
}

func TestParse_plannerDocument(t *testing.T) {
	t.Parallel()

	got, err := derive.Parse([]byte(plannerDoc), routedPrompts())
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := []workflow.Step{
		{Name: "to-plan", Model: "opus", Tools: []string{"Read", "Grep", "Glob", "Write"}, Prompt: "planner/to-plan.md"},
		{Name: "to-tickets", Model: "sonnet", Tools: []string{"Read", "Write"}, Prompt: "planner/to-tickets.md"},
	}
	noEffort := cmpopts.EquateComparable(option.Option[workflow.Effort]{})
	if diff := cmp.Diff(want, got.Planner, noEffort); diff != "" || len(got.Steps) != 0 {
		t.Errorf("Parse() = %d factory steps, planner mismatch (-want +got):\n%s", len(got.Steps), diff)
	}
}

func TestParse_routesRefused(t *testing.T) {
	t.Parallel()

	const (
		unreached = "  - name: a\n    verdicts: [{name: ok, to: b}]\n" +
			"  - name: b\n    verdicts: [{name: ok, to: a}]\n\nevents:\n"
		messages = "messages: {to: implement}"
		redCI    = "prompt: v1/fix-ci.md\n"
	)

	t.Run("the refusal names the step or event and the route", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name, doc, old, new, step, route string
		}{
			{"unknown step", factoryDoc, "failed, to: fix}", "failed, to: nope}", "check", "failed -> nope"},
			{"unreached cycle", factoryDoc, "\nevents:\n", unreached, "a", ""},
			{"command missing failed", factoryDoc, "      - {name: failed, to: park}\n", "", "setup", "passed -> read"},
			{
				"command extra verdict", factoryDoc, "failed, to: fix}", "failed, to: fix}\n      - {name: odd, to: park}",
				"check", "passed -> review, failed -> fix, odd -> park",
			},
			{
				"repeated verdict", factoryDoc, "name: answered, to: done}\n      - {name: blocked",
				"name: done, to: done}\n      - {name: blocked", "implement", "done -> done",
			},
			{"no verdicts", factoryDoc, "    verdicts:\n      - {name: written, to: done}\n", "", "pr", ""},
			{"reserved done", factoryDoc, "\nevents:\n", "  - name: done\n\nevents:\n", "done", ""},
			{"reserved event name", factoryDoc, "\nevents:\n", "  - name: redCI\n\nevents:\n", "redCI", ""},
			{
				"command pr step", factoryDoc, "model: haiku\n    tools: [Read]\n    prompt: v1/pr.md",
				"command: verify", "pr", "",
			},
			{"bad judges", factoryDoc, "judges: commit", "judges: vibes", "check", ""},
			{"event to nothing", factoryDoc, messages, "messages: {to: nope}", "messages", "to nope"},
			{"event with both", factoryDoc, messages, "messages: {to: implement, model: haiku}", "messages", ""},
			{"event with neither", factoryDoc, messages, "messages: {}", "messages", ""},
			{"event without a prompt", factoryDoc, redCI, "\n", "redCI", ""},
			{
				"event route to nothing", factoryDoc, "to: review, commits", "to: nope, commits",
				"reviewComments", "addressed -> nope",
			},
			{
				"planner verdicts", plannerDoc, "name: to-plan\n",
				"name: to-plan\n    verdicts: [{name: ok, to: done}]\n", "to-plan", "ok -> done",
			},
			{"planner judges", plannerDoc, "name: to-plan\n", "name: to-plan\n    judges: commit\n", "to-plan", ""},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				_, err := derive.Parse([]byte(strings.Replace(tt.doc, tt.old, tt.new, 1)), routedPrompts())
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

	t.Run("effort is refused on a bad value or a step that runs no agent", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name, doc, old, new, step string
		}{
			{"unknown value", factoryDoc, "model: haiku\n", "model: haiku\n    effort: huge\n", "read"},
			{"command step", factoryDoc, "command: setup\n", "command: setup\n    effort: low\n", "setup"},
			{"event unknown value", factoryDoc, redCI, redCI + "    effort: huge\n", "redCI"},
			{"event that carries on", factoryDoc, messages, "messages: {to: implement, effort: low}", "messages"},
			{"planner", plannerDoc, "model: opus\n", "model: opus\n    effort: huge\n", "to-plan"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				_, err := derive.Parse([]byte(strings.Replace(tt.doc, tt.old, tt.new, 1)), routedPrompts())
				var refused *derive.RouteError
				if !errors.As(err, &refused) {
					t.Fatalf("Parse() = %v, want a *RouteError", err)
				}
				if refused.Step != tt.step {
					t.Errorf("Parse() names step %q, want %q", refused.Step, tt.step)
				}
			})
		}
	})

	t.Run("other invalid documents are refused", func(t *testing.T) {
		t.Parallel()
		tests := []struct{ name, doc, old, new string }{
			{"v2 Workflow kind", factoryDoc, "kind: Factory", "kind: Workflow"},
			{"v1 field", factoryDoc, "maxFixRounds: 2\n", "onFailure: fix\n"},
			{"unknown event", factoryDoc, messages, "nudge: {to: implement}"},
			{"unknown event field", factoryDoc, messages, "messages: {to: implement, judges: commit}"},
			{"event command", factoryDoc, redCI, redCI + "    command: verify\n"},
			{"planner command", plannerDoc, "name: to-plan\n", "name: to-plan\n    command: verify\n"},
			{"planner events", plannerDoc, "steps:\n", "events: {messages: {to: done}}\nsteps:\n"},
			{"empty planner", plannerDoc, plannerDoc[strings.Index(plannerDoc, "steps:"):], "steps: []\n"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if _, err := derive.Parse([]byte(strings.Replace(tt.doc, tt.old, tt.new, 1)), routedPrompts()); err == nil {
					t.Error("Parse() = nil error, want a refusal")
				}
			})
		}
	})
}
