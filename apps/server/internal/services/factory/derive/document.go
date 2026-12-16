package derive

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

const (
	APIVersion = "ccx/v1"
	KindName   = "Workflow"
)

type Document struct {
	APIVersion string                    `yaml:"apiVersion" json:"apiVersion"`
	Kind       string                    `yaml:"kind" json:"kind"`
	Name       string                    `yaml:"name" json:"name"`
	Factory    FactoryDoc                `yaml:"factory" json:"factory"`
	Planner    option.Option[PlannerDoc] `yaml:"planner,omitempty" json:"planner,omitempty"`
}

type PlannerDoc struct {
	Steps []StepDoc `yaml:"steps" json:"steps"`
}

type FactoryDoc struct {
	MaxFixRounds int       `yaml:"maxFixRounds" json:"maxFixRounds"`
	OnFailure    string    `yaml:"onFailure,omitempty" json:"onFailure,omitempty"`
	Messages     string    `yaml:"messages,omitempty" json:"messages,omitempty"`
	PullRequest  string    `yaml:"pullRequest,omitempty" json:"pullRequest,omitempty"`
	Steps        []StepDoc `yaml:"steps" json:"steps"`
}

type StepDoc struct {
	Name    string   `yaml:"name" json:"name"`
	Command string   `yaml:"command,omitempty" json:"command,omitempty"`
	Model   string   `yaml:"model,omitempty" json:"model,omitempty"`
	Tools   []string `yaml:"tools,omitempty" json:"tools,omitempty"`
	Prompt  string   `yaml:"prompt,omitempty" json:"prompt,omitempty"`
	Writes  bool     `yaml:"writes,omitempty" json:"writes,omitempty"`
	Resumes bool     `yaml:"resumes,omitempty" json:"resumes,omitempty"`
}

func Parse(doc []byte, prompts map[string][]byte) (workflow.Workflow, error) {
	var d Document
	dec := yaml.NewDecoder(bytes.NewReader(doc))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil && !errors.Is(err, io.EOF) {
		return workflow.Workflow{}, fmt.Errorf("decode workflow document: %w", err)
	}
	if err := d.validate(); err != nil {
		return workflow.Workflow{}, err
	}
	w := workflow.Workflow{
		Ref:          workflow.Ref{Name: d.Name},
		MaxFixRounds: d.Factory.MaxFixRounds,
		OnFailure:    option.None[workflow.StepName](),
		Steps:        make([]workflow.Step, len(d.Factory.Steps)),
		Messages:     workflow.StepName(d.Factory.Messages),
		PullRequest:  option.None[workflow.StepName](),
	}
	if d.Factory.PullRequest != "" {
		w.PullRequest = option.Some(workflow.StepName(d.Factory.PullRequest))
	}
	if d.Factory.OnFailure != "" {
		w.OnFailure = option.Some(workflow.StepName(d.Factory.OnFailure))
	}
	for i, s := range d.Factory.Steps {
		step := workflow.Step{
			Name: workflow.StepName(s.Name), Command: workflow.CommandKind(s.Command),
			Model: s.Model, Tools: s.Tools, Writes: s.Writes, Resumes: s.Resumes,
		}
		if s.Prompt != "" {
			body, ok := prompts[s.Prompt]
			if !ok {
				return workflow.Workflow{}, fmt.Errorf("step %s: prompt file %q was not supplied", s.Name, s.Prompt)
			}
			step.Prompt = string(body)
		}
		w.Steps[i] = step
	}
	w.Hash = hash(w)
	return w, nil
}

func (d Document) validate() error {
	switch {
	case d.APIVersion != APIVersion:
		return fmt.Errorf("apiVersion is %q, want %q", d.APIVersion, APIVersion)
	case d.Kind != KindName:
		return fmt.Errorf("kind is %q, want %q", d.Kind, KindName)
	case d.Name == "":
		return errors.New("name is empty")
	case len(d.Factory.Steps) == 0:
		return errors.New("factory.steps is empty")
	case d.Factory.MaxFixRounds < 0:
		return errors.New("factory.maxFixRounds is negative")
	}
	seen := make(map[string]bool, len(d.Factory.Steps))
	for i, s := range d.Factory.Steps {
		switch {
		case s.Name == "":
			return fmt.Errorf("step %d has no name", i+1)
		case seen[s.Name]:
			return fmt.Errorf("step %s is repeated", s.Name)
		case !slices.Contains([]string{"", "setup", "verify"}, s.Command):
			return fmt.Errorf("step %s: command %q is not setup or verify", s.Name, s.Command)
		case s.Command != "" && (s.Prompt != "" || s.Model != "" || len(s.Tools) > 0):
			return fmt.Errorf("step %s: a command step takes no prompt, model or tools", s.Name)
		}
		seen[s.Name] = true
	}
	if f := d.Factory.OnFailure; f != "" && !seen[f] {
		return fmt.Errorf("factory.onFailure names %q, which is not a step", f)
	}
	if m := d.Factory.Messages; m != "" && !seen[m] {
		return fmt.Errorf("factory.messages names %q, which is not a step", m)
	}
	if p := d.Factory.PullRequest; p != "" && !seen[p] {
		return fmt.Errorf("factory.pullRequest names %q, which is not a step", p)
	}
	return nil
}

func hash(w workflow.Workflow) string {
	b, err := json.Marshal(w)
	if err != nil {
		panic("marshal workflow " + w.Ref.Name + ": " + err.Error())
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
