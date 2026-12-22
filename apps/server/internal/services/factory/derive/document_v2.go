package derive

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
)

const (
	toDone = "done"
	toPark = "park"
)

type RouteError struct {
	Step, Route, Reason string
	Planner             bool
}

func (e *RouteError) Error() string {
	msg := "step " + e.Step
	if e.Planner {
		msg = "planner " + msg
	}
	if e.Route != "" {
		msg += ": route " + e.Route
	}
	return msg + ": " + e.Reason
}

type documentV2 struct {
	APIVersion string                      `yaml:"apiVersion"`
	Kind       string                      `yaml:"kind"`
	Name       string                      `yaml:"name"`
	Factory    FactoryDocV2                `yaml:"factory"`
	Planner    option.Option[plannerDocV2] `yaml:"planner,omitempty"`
}

type plannerDocV2 struct {
	Steps []StepDocV2 `yaml:"steps"`
}

type FactoryDocV2 struct {
	MaxFixRounds int         `yaml:"maxFixRounds"`
	PullRequest  string      `yaml:"pullRequest,omitempty"`
	Inputs       InputsDoc   `yaml:"inputs"`
	Steps        []StepDocV2 `yaml:"steps"`
}

type InputsDoc struct {
	RedCI          string `yaml:"redCI,omitempty"`
	ReviewComments string `yaml:"reviewComments,omitempty"`
	Conflicts      string `yaml:"conflicts,omitempty"`
	Messages       string `yaml:"messages,omitempty"`
}

type StepDocV2 struct {
	Name     string       `yaml:"name"`
	Command  string       `yaml:"command,omitempty"`
	Model    string       `yaml:"model,omitempty"`
	Tools    []string     `yaml:"tools,omitempty"`
	Prompt   string       `yaml:"prompt,omitempty"`
	Resumes  bool         `yaml:"resumes,omitempty"`
	Judges   string       `yaml:"judges,omitempty"`
	Verdicts []VerdictDoc `yaml:"verdicts"`
}

type VerdictDoc struct {
	Name    string `yaml:"name"`
	To      string `yaml:"to"` // a step name, or the reserved words done and park
	Commits bool   `yaml:"commits,omitempty"`
}

func (s StepDocV2) common() StepDoc {
	return StepDoc{
		Name: s.Name, Command: s.Command, Model: s.Model, Tools: s.Tools, Prompt: s.Prompt, Resumes: s.Resumes,
	}
}

func (v VerdictDoc) route() workflow.Route {
	r := workflow.Route{Verdict: workflow.Verdict(v.Name), Commits: v.Commits}
	switch v.To {
	case toDone:
		r.Kind = workflow.RouteDone
	case toPark:
		r.Kind = workflow.RoutePark
	default:
		r.Kind, r.Step = workflow.RouteStep, workflow.StepName(v.To)
	}
	return r
}

func commonSteps(steps []StepDocV2) []StepDoc {
	out := make([]StepDoc, len(steps))
	for i, s := range steps {
		out[i] = s.common()
	}
	return out
}

func parseRoutes(doc []byte, prompts map[string][]byte) (workflow.Workflow, error) {
	var d documentV2
	if err := decode(doc, &d); err != nil {
		return workflow.Workflow{}, err
	}
	if err := d.validate(); err != nil {
		return workflow.Workflow{}, err
	}
	in := d.Factory.Inputs
	w := workflow.Workflow{
		Ref:          workflow.Ref{Name: d.Name},
		MaxFixRounds: d.Factory.MaxFixRounds,
		OnFailure:    option.None[workflow.StepName](),
		PullRequest:  option.None[workflow.StepName](),
		Format:       workflow.FormatRoutes,
		Inputs: workflow.Inputs{
			RedCI:          workflow.StepName(in.RedCI),
			ReviewComments: workflow.StepName(in.ReviewComments),
			Conflicts:      workflow.StepName(in.Conflicts),
			Messages:       workflow.StepName(in.Messages),
		},
	}
	if d.Factory.PullRequest != "" {
		w.PullRequest = option.Some(workflow.StepName(d.Factory.PullRequest))
	}
	var err error
	if w.Steps, err = buildSteps(commonSteps(d.Factory.Steps), prompts); err != nil {
		return workflow.Workflow{}, err
	}
	for i, s := range d.Factory.Steps {
		w.Steps[i].Judges = workflow.Judges(s.Judges)
		for _, v := range s.Verdicts {
			w.Steps[i].Routes = append(w.Steps[i].Routes, v.route())
		}
	}
	if p, ok := d.Planner.Get(); ok {
		if w.Planner, err = buildSteps(commonSteps(p.Steps), prompts); err != nil {
			return workflow.Workflow{}, fmt.Errorf("planner: %w", err)
		}
	}
	w.Hash = hash(w)
	return w, nil
}

func (d documentV2) validate() error {
	switch {
	case d.Kind != KindName:
		return fmt.Errorf("kind is %q, want %q", d.Kind, KindName)
	case d.Name == "":
		return errors.New("name is empty")
	case len(d.Factory.Steps) == 0:
		return errors.New("factory.steps is empty")
	case d.Factory.MaxFixRounds < 0:
		return errors.New("factory.maxFixRounds is negative")
	}
	seen, err := validateSteps(commonSteps(d.Factory.Steps))
	if err != nil {
		return err
	}
	for _, s := range d.Factory.Steps {
		if err := s.validate(seen); err != nil {
			return err
		}
	}
	if p, ok := d.Planner.Get(); ok {
		if err := validatePlanner(commonSteps(p.Steps), seen); err != nil {
			return err
		}
		for _, s := range p.Steps {
			if len(s.Verdicts) > 0 {
				v := s.Verdicts[0]
				return &RouteError{
					Step: s.Name, Route: v.Name + " -> " + v.To, Reason: "a planner step takes no verdicts", Planner: true,
				}
			}
			if s.Judges != "" {
				return &RouteError{Step: s.Name, Reason: "a planner step judges nothing", Planner: true}
			}
		}
	}
	in := d.Factory.Inputs
	for _, ref := range []struct{ field, step string }{
		{"inputs.redCI", in.RedCI},
		{"inputs.reviewComments", in.ReviewComments},
		{"inputs.conflicts", in.Conflicts},
		{"inputs.messages", in.Messages},
		{"pullRequest", d.Factory.PullRequest},
	} {
		if ref.step != "" && !seen[ref.step] {
			return fmt.Errorf("factory.%s names %q, which is not a step", ref.field, ref.step)
		}
	}
	return d.Factory.validateReachable()
}

func (s StepDocV2) validate(steps map[string]bool) error {
	switch {
	case s.Name == toDone || s.Name == toPark:
		return &RouteError{Step: s.Name, Reason: s.Name + " is a reserved word"}
	case !slices.Contains([]workflow.Judges{
		workflow.JudgesNothing, workflow.JudgesCommit, workflow.JudgesChange,
	}, workflow.Judges(s.Judges)):
		return &RouteError{Step: s.Name, Reason: fmt.Sprintf("judges %q is not commit or change", s.Judges)}
	case len(s.Verdicts) == 0:
		return &RouteError{Step: s.Name, Reason: "lists no verdicts"}
	}
	listed := make(map[string]bool, len(s.Verdicts))
	routes := make([]string, len(s.Verdicts))
	for i, v := range s.Verdicts {
		routes[i] = v.Name + " -> " + v.To
		switch {
		case v.Name == "":
			return &RouteError{Step: s.Name, Route: routes[i], Reason: "has no verdict name"}
		case listed[v.Name]:
			return &RouteError{Step: s.Name, Route: routes[i], Reason: "repeats verdict " + v.Name}
		case v.To != toDone && v.To != toPark && !steps[v.To]:
			return &RouteError{Step: s.Name, Route: routes[i], Reason: "names no step"}
		}
		listed[v.Name] = true
	}
	passFail := len(listed) == 2 && listed[string(workflow.VerdictPassed)] && listed[string(workflow.VerdictFailed)]
	if s.Command != "" && !passFail {
		return &RouteError{
			Step: s.Name, Route: strings.Join(routes, ", "),
			Reason: "a command step lists exactly the verdicts passed and failed",
		}
	}
	return nil
}

func (f FactoryDocV2) validateReachable() error {
	verdicts := make(map[string][]VerdictDoc, len(f.Steps))
	for _, s := range f.Steps {
		verdicts[s.Name] = s.Verdicts
	}
	in := f.Inputs
	queue := []string{f.Steps[0].Name, in.RedCI, in.ReviewComments, in.Conflicts, in.Messages}
	reached := make(map[string]bool, len(f.Steps))
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if reached[name] {
			continue
		}
		reached[name] = true
		for _, v := range verdicts[name] {
			queue = append(queue, v.To)
		}
	}
	for _, s := range f.Steps {
		if !reached[s.Name] {
			return &RouteError{Step: s.Name, Reason: "no route or input reaches it"}
		}
	}
	return nil
}
