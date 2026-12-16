package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type WorkflowPreview struct {
	Name     string             `json:"name"`
	Revision int                `json:"revision"`
	Steps    []WorkflowStepView `json:"steps"`
	Rules    WorkflowRulesView  `json:"rules"`
	Diff     string             `json:"diff"`
}

type WorkflowStepView struct {
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Model   string   `json:"model"`
	Tools   []string `json:"tools"`
	Prompt  string   `json:"prompt"`
	Writes  bool     `json:"writes"`
	Resumes bool     `json:"resumes"`
}

type WorkflowRulesView struct {
	MaxFixRounds int    `json:"max_fix_rounds"`
	OnFailure    string `json:"on_failure"`
	Messages     string `json:"messages"`
}

func NewWorkflowPreview(p factory.Previewed) WorkflowPreview {
	out := WorkflowPreview{
		Name:  p.Next.Ref.Name,
		Steps: make([]WorkflowStepView, len(p.Next.Steps)),
		Rules: WorkflowRulesView{
			MaxFixRounds: p.Next.MaxFixRounds, OnFailure: string(p.Next.OnFailure.UnwrapOr("")),
			Messages: string(p.Next.Messages),
		},
	}
	for i, s := range p.Next.Steps {
		out.Steps[i] = WorkflowStepView{
			Name: string(s.Name), Command: string(s.Command), Model: s.Model,
			Tools: slices.Clone(s.Tools), Prompt: s.Prompt, Writes: s.Writes, Resumes: s.Resumes,
		}
		if out.Steps[i].Tools == nil {
			out.Steps[i].Tools = []string{}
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

func workflowLines(w workflow.Workflow) []string {
	lines := []string{
		fmt.Sprintf("maxFixRounds: %d", w.MaxFixRounds),
		"onFailure: " + string(w.OnFailure.UnwrapOr("")),
		"messages: " + string(w.Messages),
	}
	if w.PullRequest.IsSome() {
		lines = append(lines, "pullRequest: "+string(w.PullRequest.Unwrap()))
	}
	for _, s := range w.Steps {
		lines = append(lines, fmt.Sprintf("step %s command=%s model=%s tools=%s writes=%t resumes=%t",
			s.Name, s.Command, s.Model, strings.Join(s.Tools, ","), s.Writes, s.Resumes))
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
