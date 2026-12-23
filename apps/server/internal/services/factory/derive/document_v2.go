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
	kindFactory = "Factory"
	kindPlanner = "Planner"

	toDone = "done"
	toPark = "park"

	pullRequestStep = "pr"
)

type RouteError struct {
	Step, Route, Reason string
	Planner, Event      bool
}

func (e *RouteError) Error() string {
	msg := "step " + e.Step
	switch {
	case e.Planner:
		msg = "planner " + msg
	case e.Event:
		msg = "event " + e.Step
	}
	if e.Route != "" {
		msg += ": route " + e.Route
	}
	return msg + ": " + e.Reason
}

type FactoryDocV2 struct {
	APIVersion   string      `yaml:"apiVersion"`
	Kind         string      `yaml:"kind"`
	Name         string      `yaml:"name"`
	MaxFixRounds int         `yaml:"maxFixRounds"`
	Steps        []StepDocV2 `yaml:"steps"`
	Events       EventsDoc   `yaml:"events"`
}

type PlannerDocV2 struct {
	APIVersion string      `yaml:"apiVersion"`
	Kind       string      `yaml:"kind"`
	Name       string      `yaml:"name"`
	Steps      []StepDocV2 `yaml:"steps"`
}

type EventsDoc struct {
	Conflicts      option.Option[EventDoc] `yaml:"conflicts,omitempty"`
	RedCI          option.Option[EventDoc] `yaml:"redCI,omitempty"`
	ReviewComments option.Option[EventDoc] `yaml:"reviewComments,omitempty"`
	Messages       option.Option[EventDoc] `yaml:"messages,omitempty"`
}

type EventDoc struct {
	To       string       `yaml:"to,omitempty"`
	Model    string       `yaml:"model,omitempty"`
	Effort   string       `yaml:"effort,omitempty"`
	Tools    []string     `yaml:"tools,omitempty"`
	Prompt   string       `yaml:"prompt,omitempty"`
	Resumes  bool         `yaml:"resumes,omitempty"`
	Verdicts []VerdictDoc `yaml:"verdicts,omitempty"`
}

type StepDocV2 struct {
	Name     string       `yaml:"name"`
	Command  string       `yaml:"command,omitempty"`
	Model    string       `yaml:"model,omitempty"`
	Effort   string       `yaml:"effort,omitempty"`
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

type namedEvent struct {
	name workflow.StepName
	doc  EventDoc
}

func (e EventsDoc) listed() []namedEvent {
	var out []namedEvent
	for _, f := range []struct {
		name workflow.StepName
		doc  option.Option[EventDoc]
	}{
		{workflow.EventConflicts, e.Conflicts},
		{workflow.EventRedCI, e.RedCI},
		{workflow.EventReviewComments, e.ReviewComments},
		{workflow.EventMessages, e.Messages},
	} {
		if doc, ok := f.doc.Get(); ok {
			out = append(out, namedEvent{f.name, doc})
		}
	}
	return out
}

func (s StepDocV2) common() StepDoc {
	return StepDoc{
		Name: s.Name, Command: s.Command, Model: s.Model, Tools: s.Tools, Prompt: s.Prompt, Resumes: s.Resumes,
	}
}

func route(verdict, to string, commits bool) workflow.Route {
	r := workflow.Route{Verdict: workflow.Verdict(verdict), Commits: commits}
	switch to {
	case toDone:
		r.Kind = workflow.RouteDone
	case toPark:
		r.Kind = workflow.RoutePark
	default:
		r.Kind, r.Step = workflow.RouteStep, workflow.StepName(to)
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

func buildRouted(docs []StepDocV2, prompts map[string][]byte) ([]workflow.Step, error) {
	steps, err := buildSteps(commonSteps(docs), prompts)
	if err != nil {
		return nil, err
	}
	for i, s := range docs {
		if s.Effort != "" {
			steps[i].Effort = option.Some(workflow.Effort(s.Effort))
		}
		steps[i].Judges = workflow.Judges(s.Judges)
		for _, v := range s.Verdicts {
			steps[i].Routes = append(steps[i].Routes, route(v.Name, v.To, v.Commits))
		}
	}
	return steps, nil
}

func parseRoutes(doc []byte, kind string, prompts map[string][]byte) (workflow.Workflow, error) {
	var (
		w   workflow.Workflow
		err error
	)
	switch kind {
	case kindFactory:
		w, err = parseFactory(doc, prompts)
	case kindPlanner:
		w, err = parsePlanner(doc, prompts)
	default:
		err = fmt.Errorf("kind is %q, want %s, %s or Binding", kind, kindFactory, kindPlanner)
	}
	if err != nil {
		return workflow.Workflow{}, err
	}
	w.Format = workflow.FormatRoutes
	w.Hash = hash(w)
	return w, nil
}

func parseFactory(doc []byte, prompts map[string][]byte) (workflow.Workflow, error) {
	var d FactoryDocV2
	if err := decode(doc, &d); err != nil {
		return workflow.Workflow{}, err
	}
	if err := d.validate(); err != nil {
		return workflow.Workflow{}, err
	}
	w := workflow.Workflow{
		Ref:          workflow.Ref{Name: d.Name},
		MaxFixRounds: d.MaxFixRounds,
		OnFailure:    option.None[workflow.StepName](),
		PullRequest:  option.None[workflow.StepName](),
	}
	if slices.ContainsFunc(d.Steps, func(s StepDocV2) bool { return s.Name == pullRequestStep }) {
		w.PullRequest = option.Some(workflow.StepName(pullRequestStep))
	}
	var err error
	if w.Steps, err = buildRouted(d.Steps, prompts); err != nil {
		return workflow.Workflow{}, err
	}
	for _, e := range d.Events.listed() {
		if e.doc.To != "" {
			alias := workflow.Step{Name: e.name, Routes: []workflow.Route{route("", e.doc.To, false)}}
			w.Events = append(w.Events, alias)
			continue
		}
		own, err := buildRouted([]StepDocV2{{
			Name: string(e.name), Model: e.doc.Model, Effort: e.doc.Effort, Tools: e.doc.Tools, Prompt: e.doc.Prompt,
			Resumes: e.doc.Resumes, Verdicts: e.doc.Verdicts,
		}}, prompts)
		if err != nil {
			return workflow.Workflow{}, err
		}
		w.Events = append(w.Events, own...)
	}
	return w, nil
}

func parsePlanner(doc []byte, prompts map[string][]byte) (workflow.Workflow, error) {
	var d PlannerDocV2
	if err := decode(doc, &d); err != nil {
		return workflow.Workflow{}, err
	}
	if err := d.validate(); err != nil {
		return workflow.Workflow{}, err
	}
	w := workflow.Workflow{
		Ref:         workflow.Ref{Name: d.Name},
		OnFailure:   option.None[workflow.StepName](),
		PullRequest: option.None[workflow.StepName](),
	}
	var err error
	if w.Planner, err = buildRouted(d.Steps, prompts); err != nil {
		return workflow.Workflow{}, err
	}
	return w, nil
}

func (d PlannerDocV2) validate() error {
	if d.Name == "" {
		return errors.New("name is empty")
	}
	if err := validatePlanner(commonSteps(d.Steps)); err != nil {
		return err
	}
	for _, s := range d.Steps {
		if isReserved(s.Name) {
			return &RouteError{Step: s.Name, Reason: s.Name + " is a reserved word", Planner: true}
		}
		if len(s.Verdicts) > 0 {
			v := s.Verdicts[0]
			return &RouteError{
				Step: s.Name, Route: v.Name + " -> " + v.To, Reason: "a planner step takes no verdicts", Planner: true,
			}
		}
		if s.Judges != "" {
			return &RouteError{Step: s.Name, Reason: "a planner step judges nothing", Planner: true}
		}
		if err := checkEffort(s.Effort); err != nil {
			return &RouteError{Step: s.Name, Reason: err.Error(), Planner: true}
		}
	}
	return nil
}

func (d FactoryDocV2) validate() error {
	switch {
	case d.Name == "":
		return errors.New("name is empty")
	case len(d.Steps) == 0:
		return errors.New("steps is empty")
	case d.MaxFixRounds < 0:
		return errors.New("maxFixRounds is negative")
	}
	seen, err := validateSteps(commonSteps(d.Steps))
	if err != nil {
		return err
	}
	for _, s := range d.Steps {
		if err := s.validate(seen); err != nil {
			return err
		}
	}
	for _, e := range d.Events.listed() {
		if err := e.validate(seen); err != nil {
			return err
		}
	}
	return d.validateReachable()
}

func isReserved(step string) bool {
	return slices.Contains([]string{
		toDone, toPark, string(workflow.EventConflicts), string(workflow.EventRedCI),
		string(workflow.EventReviewComments), string(workflow.EventMessages),
	}, step)
}

func (s StepDocV2) validate(steps map[string]bool) error {
	switch {
	case isReserved(s.Name):
		return &RouteError{Step: s.Name, Reason: s.Name + " is a reserved word"}
	case s.Name == pullRequestStep && s.Command != "":
		return &RouteError{Step: s.Name, Reason: "a step named pr writes the pull request, so it must be an agent step"}
	case !slices.Contains([]workflow.Judges{
		workflow.JudgesNothing, workflow.JudgesCommit, workflow.JudgesChange,
	}, workflow.Judges(s.Judges)):
		return &RouteError{Step: s.Name, Reason: fmt.Sprintf("judges %q is not commit or change", s.Judges)}
	case len(s.Verdicts) == 0:
		return &RouteError{Step: s.Name, Reason: "lists no verdicts"}
	case s.Command != "" && s.Effort != "":
		return &RouteError{Step: s.Name, Reason: "a command step takes no effort"}
	}
	if err := checkEffort(s.Effort); err != nil {
		return &RouteError{Step: s.Name, Reason: err.Error()}
	}
	if refused := validateVerdicts(s.Verdicts, steps); refused != nil {
		refused.Step = s.Name
		return refused
	}
	passFail := len(s.Verdicts) == 2 &&
		slices.ContainsFunc(s.Verdicts, func(v VerdictDoc) bool { return v.Name == string(workflow.VerdictPassed) }) &&
		slices.ContainsFunc(s.Verdicts, func(v VerdictDoc) bool { return v.Name == string(workflow.VerdictFailed) })
	if s.Command != "" && !passFail {
		routes := make([]string, len(s.Verdicts))
		for i, v := range s.Verdicts {
			routes[i] = v.Name + " -> " + v.To
		}
		return &RouteError{
			Step: s.Name, Route: strings.Join(routes, ", "),
			Reason: "a command step lists exactly the verdicts passed and failed",
		}
	}
	return nil
}

func (e namedEvent) validate(steps map[string]bool) error {
	d := e.doc
	own := d.Model != "" || d.Effort != "" || len(d.Tools) > 0 || d.Prompt != "" || d.Resumes || len(d.Verdicts) > 0
	refused := &RouteError{Step: string(e.name), Event: true}
	if err := checkEffort(d.Effort); err != nil {
		refused.Reason = err.Error()
		return refused
	}
	switch {
	case d.To != "" && own:
		refused.Reason = "takes either to, or a prompt and verdicts of its own, not both"
	case d.To != "" && !routable(d.To, steps):
		refused.Route, refused.Reason = "to "+d.To, "names no step"
	case d.To != "":
		return nil
	case d.Prompt == "" || len(d.Verdicts) == 0:
		refused.Reason = "takes either to, or both a prompt and verdicts"
	default:
		if refused = validateVerdicts(d.Verdicts, steps); refused == nil {
			return nil
		}
		refused.Step, refused.Event = string(e.name), true
	}
	return refused
}

func checkEffort(effort string) error {
	if effort == "" {
		return nil
	}
	if _, err := workflow.ParseEffort(effort); err != nil {
		return fmt.Errorf("parse step effort: %w", err)
	}
	return nil
}

func routable(to string, steps map[string]bool) bool {
	return to == toDone || to == toPark || steps[to]
}

func validateVerdicts(verdicts []VerdictDoc, steps map[string]bool) *RouteError {
	listed := make(map[string]bool, len(verdicts))
	for _, v := range verdicts {
		r := v.Name + " -> " + v.To
		switch {
		case v.Name == "":
			return &RouteError{Route: r, Reason: "has no verdict name"}
		case listed[v.Name]:
			return &RouteError{Route: r, Reason: "repeats verdict " + v.Name}
		case !routable(v.To, steps):
			return &RouteError{Route: r, Reason: "names no step"}
		}
		listed[v.Name] = true
	}
	return nil
}

func (d FactoryDocV2) validateReachable() error {
	verdicts := make(map[string][]VerdictDoc, len(d.Steps))
	for _, s := range d.Steps {
		verdicts[s.Name] = s.Verdicts
	}
	queue := []string{d.Steps[0].Name}
	for _, e := range d.Events.listed() {
		queue = append(queue, e.doc.To)
		for _, v := range e.doc.Verdicts {
			queue = append(queue, v.To)
		}
	}
	reached := make(map[string]bool, len(d.Steps))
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
	for _, s := range d.Steps {
		if !reached[s.Name] {
			return &RouteError{Step: s.Name, Reason: "no route or event reaches it"}
		}
	}
	return nil
}
