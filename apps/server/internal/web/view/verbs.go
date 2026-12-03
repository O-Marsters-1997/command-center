package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

type VerbButton struct {
	Verb    derive.Verb `json:"verb"`
	Label   string      `json:"label"`
	Key     string      `json:"key"`
	Confirm string      `json:"confirm"`
	Pending bool        `json:"pending"`
}

type verbPresentation struct {
	label   func(Row) string
	key     string
	confirm func(Row) string
}

var verbTable = map[derive.Verb]verbPresentation{
	derive.VerbCancel: {
		label: func(Row) string { return "disarm" },
	},
	derive.VerbKill: {
		confirm: func(r Row) string {
			return confirmation(
				derive.VerbKill, r,
				"signals the process group of its live agent run, stopping it where it is",
				"pgid", r.Pgid,
			)
		},
	},
	derive.VerbReRun: {key: "r"},
	derive.VerbRemoveWorktree: {
		key: "e",
		confirm: func(r Row) string {
			return confirmation(derive.VerbRemoveWorktree, r,
				"closes its GitHub issue, deletes its worktree from disk, and drops it from the board", "worktree", r.Worktree)
		},
	},
}

func (r Row) VerbButtons() []VerbButton {
	var buttons []VerbButton
	for _, verb := range r.Verbs {
		if verb == derive.VerbLaunch || verb == derive.VerbFollowUp {
			continue
		}
		spec := verbTable[verb]
		button := VerbButton{
			Verb: verb, Label: string(verb), Key: spec.key,
			Pending: slices.Contains(r.PendingVerbs, verb),
		}
		if spec.label != nil {
			button.Label = spec.label(r)
		}
		if spec.confirm != nil {
			button.Confirm = spec.confirm(r)
		}
		buttons = append(buttons, button)
	}
	return buttons
}

func confirmation(verb derive.Verb, row Row, effect, riskLabel, risk string) string {
	if risk == "" {
		risk = "none recorded"
	}
	return fmt.Sprintf("%s on %s %s. It cannot be undone. %s at risk: %s", verb, row.URL, effect, riskLabel, risk)
}

func verbKeyRow(verb derive.Verb, does string) KeyRow {
	return KeyRow{Keys: strings.ToUpper(verbTable[verb].key), Does: does}
}
