package view

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
)

type WorkflowPreview struct {
	Name     string             `json:"name"`
	Revision int                `json:"revision"`
	Steps    []WorkflowStepView `json:"steps"`
	Rules    WorkflowRulesView  `json:"rules"`
	Diff     string             `json:"diff"`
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
	Tools   []string    `json:"tools"`
	Prompt  string      `json:"prompt"`
	Resumes bool        `json:"resumes"`
	Judges  string      `json:"judges"`
	Routes  []RouteView `json:"routes"`
}

type WorkflowRulesView struct {
	MaxFixRounds   int    `json:"max_fix_rounds"`
	RedCI          string `json:"red_ci"`
	ReviewComments string `json:"review_comments"`
	Conflicts      string `json:"conflicts"`
	Messages       string `json:"messages"`
}

func NewWorkflowPreview(p factory.Previewed) WorkflowPreview {
	out := WorkflowPreview{
		Name:  p.Next.Ref.Name,
		Steps: make([]WorkflowStepView, len(p.Next.Steps)),
		Rules: workflowRules(p.Next),
	}
	for i, s := range p.Next.Steps {
		out.Steps[i] = WorkflowStepView{
			Name: string(s.Name), Command: string(s.Command), Model: s.Model,
			Tools: slices.Clone(s.Tools), Prompt: s.Prompt, Resumes: s.Resumes,
			Judges: string(s.Judges), Routes: make([]RouteView, len(s.Routes)),
		}
		if out.Steps[i].Tools == nil {
			out.Steps[i].Tools = []string{}
		}
		for j, r := range s.Routes {
			out.Steps[i].Routes[j] = RouteView{Verdict: string(r.Verdict), To: routeTarget(r), Commits: r.Commits}
		}
	}
	var before []string
	if p.HasCurrent {
		out.Revision = p.Current.Ref.Revision
		before = workflowLines(p.Current)
	}
	out.Diff = lineDiff(before, workflowLines(p.Next))
	return out
}

func workflowRules(w workflow.Workflow) WorkflowRulesView {
	in := w.Inputs
	if w.Format == workflow.FormatPassFail {
		in = workflow.Inputs{
			RedCI:          cmp.Or(w.OnFailure.UnwrapOr(""), w.Messages),
			ReviewComments: w.Messages, Conflicts: w.Messages, Messages: w.Messages,
		}
	}
	return WorkflowRulesView{
		MaxFixRounds: w.MaxFixRounds, RedCI: string(in.RedCI), ReviewComments: string(in.ReviewComments),
		Conflicts: string(in.Conflicts), Messages: string(in.Messages),
	}
}

func routeTarget(r workflow.Route) string {
	if r.Kind == workflow.RouteStep {
		return string(r.Step)
	}
	return string(r.Kind)
}

func workflowLines(w workflow.Workflow) []string {
	lines := []string{fmt.Sprintf("maxFixRounds: %d", w.MaxFixRounds)}
	if w.Format == workflow.FormatRoutes {
		lines = append(lines,
			"redCI: "+string(w.Inputs.RedCI),
			"reviewComments: "+string(w.Inputs.ReviewComments),
			"conflicts: "+string(w.Inputs.Conflicts),
			"messages: "+string(w.Inputs.Messages))
	} else {
		lines = append(lines,
			"onFailure: "+string(w.OnFailure.UnwrapOr("")),
			"messages: "+string(w.Messages))
	}
	if w.PullRequest.IsSome() {
		lines = append(lines, "pullRequest: "+string(w.PullRequest.Unwrap()))
	}
	for _, s := range w.Steps {
		head := fmt.Sprintf("step %s command=%s model=%s tools=%s", s.Name, s.Command, s.Model, strings.Join(s.Tools, ","))
		if w.Format == workflow.FormatRoutes {
			head += fmt.Sprintf(" resumes=%t judges=%s", s.Resumes, s.Judges)
		} else {
			head += fmt.Sprintf(" writes=%t resumes=%t", s.Writes, s.Resumes)
		}
		lines = append(lines, head)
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
