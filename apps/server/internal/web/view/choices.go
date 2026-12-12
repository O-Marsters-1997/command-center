package view

import (
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func titleCase(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func modelLabel(id string) string {
	parts := strings.Split(strings.TrimPrefix(id, "claude-"), "-")
	return strings.Trim(titleCase(parts[0])+" "+strings.Join(parts[1:], "."), " ")
}

func modelChoices(ids []string) []Choice {
	choices := make([]Choice, len(ids))
	for i, id := range ids {
		choices[i] = Choice{Value: id, Label: modelLabel(id)}
	}
	return choices
}

func effortChoices() []Choice {
	choices := []Choice{{Value: "", Label: "Default"}}
	for _, e := range reconcile.AllEfforts() {
		choices = append(choices, Choice{Value: string(e), Label: titleCase(string(e))})
	}
	return choices
}
