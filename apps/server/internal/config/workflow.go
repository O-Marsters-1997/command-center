package config

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"maps"
	"sync"
)

const DefaultWorkflow = "v0"

type Step struct {
	Name    string
	Command bool     `json:",omitempty"`
	Model   string   `json:",omitempty"`
	Tools   []string `json:",omitempty"`
	Prompt  string   `json:",omitempty"`
	Writes  bool     `json:",omitempty"`
	OnFail  bool     `json:",omitempty"`
}

type Workflow struct {
	Name         string
	Hash         string
	Steps        []Step
	MaxFixRounds int `json:",omitempty"`
}

//go:embed workflows/v1/*.md
var v1Prompts embed.FS

func v1Prompt(step string) string {
	b, err := v1Prompts.ReadFile("workflows/v1/" + step + ".md")
	if err != nil {
		panic("read v1 prompt " + step + ": " + err.Error())
	}
	return string(b)
}

func v1() Workflow {
	return Workflow{
		Name:         "v1",
		MaxFixRounds: 2,
		Steps: []Step{
			{Name: "setup", Command: true},
			{Name: "read", Model: "haiku", Tools: []string{"Read", "Grep", "Glob"}, Writes: true, Prompt: v1Prompt("read")},
			{
				Name: "implement", Model: "sonnet", Tools: []string{"Read", "Edit", "Write", "Bash"},
				Prompt: v1Prompt("implement"),
			},
			{Name: "check", Command: true},
			{
				Name: "review", Model: "sonnet", Tools: []string{"Read", "Grep", "Glob"}, Writes: true,
				Prompt: v1Prompt("review"),
			},
			{
				Name: "fix", Model: "sonnet", Tools: []string{"Read", "Edit", "Bash"}, OnFail: true,
				Prompt: v1Prompt("fix"),
			},
			{Name: "pr", Model: "haiku", Tools: []string{"Read"}, Writes: true, Prompt: v1Prompt("pr")},
		},
	}
}

// Workflows returns every built-in workflow, each with its hash set.
func Workflows() map[string]Workflow {
	return maps.Clone(builtinWorkflows())
}

var builtinWorkflows = sync.OnceValue(func() map[string]Workflow {
	builtin := []Workflow{
		{Name: DefaultWorkflow, Steps: []Step{{Name: "implement"}}},
		v1(),
	}
	out := make(map[string]Workflow, len(builtin))
	for _, w := range builtin {
		w.Hash = hashWorkflow(w)
		out[w.Name] = w
	}
	return out
})

func hashWorkflow(w Workflow) string {
	w.Hash = ""
	b, err := json.Marshal(w)
	if err != nil {
		panic("marshal workflow " + w.Name + ": " + err.Error())
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
