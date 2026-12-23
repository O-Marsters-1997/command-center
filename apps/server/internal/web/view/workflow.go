package view

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
)

type WorkflowPreview struct {
	Name         string              `json:"name"`
	Revision     int                 `json:"revision"`
	MaxFixRounds option.Option[int]  `json:"max_fix_rounds"`
	Steps        []WorkflowStepView  `json:"steps"`
	Events       []WorkflowEventView `json:"events"`
	Diff         string              `json:"diff"`
}

type RouteView struct {
	Verdict string `json:"verdict"`
	To      string `json:"to"`
	Commits bool   `json:"commits"`
}

type WorkflowStepView struct {
	Name    string      `json:"name"`
	Command string      `json:"command"`
	Model   string      `json:"model"`
	Effort  string      `json:"effort"`
	Tools   []string    `json:"tools"`
	Prompt  string      `json:"prompt"`
	Resumes bool        `json:"resumes"`
	Judges  string      `json:"judges"`
	Routes  []RouteView `json:"routes"`
}

type WorkflowEventView struct {
	Name      string                          `json:"name"`
	CarriesOn string                          `json:"carries_on"`
	Step      option.Option[WorkflowStepView] `json:"step"`
}

func NewWorkflowPreview(p factory.Previewed) WorkflowPreview {
	next := p.Next
	out := WorkflowPreview{Name: next.Ref.Name, MaxFixRounds: option.None[int](), Events: []WorkflowEventView{}}
	steps := next.Planner
	if len(next.Steps) > 0 {
		steps = next.Steps
		out.MaxFixRounds = option.Some(next.MaxFixRounds)
		out.Events = workflowEvents(next)
	}
	out.Steps = make([]WorkflowStepView, len(steps))
	for i, s := range steps {
		out.Steps[i] = workflowStep(s)
	}
	var before []string
	if p.HasCurrent {
		out.Revision = p.Current.Ref.Revision
		before = workflowLines(p.Current)
	}
	out.Diff = lineDiff(before, workflowLines(next))
	return out
}

func workflowStep(s workflow.Step) WorkflowStepView {
	out := WorkflowStepView{
		Name: string(s.Name), Command: string(s.Command), Model: s.Model,
		Effort: string(s.Effort.UnwrapOr("")), Tools: slices.Clone(s.Tools), Prompt: s.Prompt, Resumes: s.Resumes,
		Judges: string(s.Judges), Routes: make([]RouteView, len(s.Routes)),
	}
	if out.Tools == nil {
		out.Tools = []string{}
	}
	for i, r := range s.Routes {
		out.Routes[i] = RouteView{Verdict: string(r.Verdict), To: routeTarget(r), Commits: r.Commits}
	}
	return out
}

func workflowEvents(w workflow.Workflow) []WorkflowEventView {
	names := []workflow.StepName{
		workflow.EventConflicts, workflow.EventRedCI, workflow.EventReviewComments, workflow.EventMessages,
	}
	out := make([]WorkflowEventView, len(names))
	for i, name := range names {
		out[i] = workflowEvent(w, name)
	}
	return out
}

func workflowEvent(w workflow.Workflow, name workflow.StepName) WorkflowEventView {
	out := WorkflowEventView{Name: string(name), Step: option.None[WorkflowStepView]()}
	park := string(workflow.RoutePark)
	if w.Format == workflow.FormatPassFail {
		target := w.Messages
		if name == workflow.EventRedCI {
			target = cmp.Or(w.OnFailure.UnwrapOr(""), w.Messages)
		}
		out.CarriesOn = cmp.Or(string(target), park)
		return out
	}
	i := slices.IndexFunc(w.Events, func(s workflow.Step) bool { return s.Name == name })
	if i < 0 {
		out.CarriesOn = park
		return out
	}
	if to, ok := w.Events[i].CarriesOn().Get(); ok {
		out.CarriesOn = routeTarget(to)
		return out
	}
	out.Step = option.Some(workflowStep(w.Events[i]))
	return out
}

func routeTarget(r workflow.Route) string {
	if r.Kind == workflow.RouteStep {
		return string(r.Step)
	}
	return string(r.Kind)
}

func workflowLines(w workflow.Workflow) []string {
	var lines []string
	steps := w.Planner
	if len(w.Steps) > 0 {
		steps = w.Steps
		lines = append(lines, fmt.Sprintf("maxFixRounds: %d", w.MaxFixRounds))
	}
	if w.Format == workflow.FormatPassFail {
		lines = append(lines,
			"onFailure: "+string(w.OnFailure.UnwrapOr("")),
			"messages: "+string(w.Messages))
		if w.PullRequest.IsSome() {
			lines = append(lines, "pullRequest: "+string(w.PullRequest.Unwrap()))
		}
	}
	for _, s := range steps {
		lines = append(lines, stepLines("step", s, w.Format)...)
	}
	for _, e := range w.Events {
		if to, ok := e.CarriesOn().Get(); ok {
			lines = append(lines, fmt.Sprintf("event %s -> %s", e.Name, routeTarget(to)))
			continue
		}
		lines = append(lines, stepLines("event", e, w.Format)...)
	}
	return lines
}

func stepLines(label string, s workflow.Step, format workflow.Format) []string {
	model := s.Model
	if effort, ok := s.Effort.Get(); ok {
		model += " effort=" + string(effort)
	}
	head := fmt.Sprintf("%s %s command=%s model=%s tools=%s",
		label, s.Name, s.Command, model, strings.Join(s.Tools, ","))
	if format == workflow.FormatRoutes {
		head += fmt.Sprintf(" resumes=%t judges=%s", s.Resumes, s.Judges)
	} else {
		head += fmt.Sprintf(" writes=%t resumes=%t", s.Writes, s.Resumes)
	}
	lines := []string{head}
	for _, r := range s.Routes {
		line := fmt.Sprintf("  route %s -> %s", r.Verdict, routeTarget(r))
		if r.Commits {
			line += " commits"
		}
		lines = append(lines, line)
	}
	if s.Prompt != "" {
		for l := range strings.SplitSeq(strings.TrimRight(s.Prompt, "\n"), "\n") {
			lines = append(lines, "  "+l)
		}
	}
	return lines
}

func lineDiff(a, b []string) string {
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			out = append(out, "  "+a[i])
			i++
			j++
		case j == len(b) || (i < len(a) && lcs[i+1][j] >= lcs[i][j+1]):
			out = append(out, "- "+a[i])
			i++
		default:
			out = append(out, "+ "+b[j])
			j++
		}
	}
	return strings.Join(out, "\n")
}
