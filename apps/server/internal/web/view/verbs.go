package view

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
)

type VerbButton struct {
	Verb      derive.Verb            `json:"verb"`
	Label     string                 `json:"label"`
	Key       string                 `json:"key"`
	Section   VerbSection            `json:"section"`
	Available bool                   `json:"available"`
	Why       string                 `json:"why"`
	Confirm   option.Option[Confirm] `json:"confirm"`
	Pending   bool                   `json:"pending"`
}

type verbPresentation struct {
	label   string
	key     string
	section VerbSection
	effect  string
}

var verbTable = map[derive.Verb]verbPresentation{
	derive.VerbCancel: {label: "disarm"},
	derive.VerbKill: {
		section: SectionDanger,
		effect:  "signals the process group of its live agent run, stopping it where it is",
	},
	derive.VerbReRun: {key: "r"},
	derive.VerbRemoveWorktree: {
		label: "Settle", key: "e", section: SectionDanger,
		effect: "closes its GitHub issue, deletes its worktree from disk, and freezes a record of the session",
	},
	derive.VerbRaise:     {label: "Raise PR", key: "i", section: SectionPR},
	derive.VerbAdoptHead: {section: SectionPR},
	derive.VerbFollowUp:  {label: "Reply", key: "n"},
	derive.VerbRetryPush: {label: "Retry push", key: "p"},
	derive.VerbRefresh:   {key: "f"},
	derive.VerbTakeOver:  {label: "Take over", key: "t"},
	derive.VerbHandBack:  {label: "Hand back", key: "h"},
}

func (r Row) VerbButtons() []VerbButton {
	buttons := make([]VerbButton, len(r.Availabilities))
	for i, a := range r.Availabilities {
		spec := verbTable[a.Verb]
		buttons[i] = VerbButton{
			Verb: a.Verb, Label: cmp.Or(spec.label, string(a.Verb)), Key: spec.key,
			Section: cmp.Or(spec.section, SectionRun), Available: a.Available, Why: a.Why,
			Pending: slices.Contains(r.PendingVerbs, a.Verb),
		}
		if spec.effect != "" {
			buttons[i].Confirm = option.Some(r.confirm(a, spec.effect))
		}
	}
	return buttons
}

func (r Row) confirm(a derive.Availability, effect string) Confirm {
	risk := make([]viewkit.Figure, len(a.Risk))
	for i, item := range a.Risk {
		risk[i] = viewkit.Figure{Label: item.Label, Value: item.Value}
	}
	return Confirm{
		Title:  fmt.Sprintf("%s %s?", a.Verb, r.Ref),
		Body:   fmt.Sprintf("%s on %s %s. It cannot be undone.", a.Verb, r.URL, effect),
		Risk:   risk,
		Action: string(a.Verb),
	}
}

func verbKeyRow(verb derive.Verb, does string) KeyRow {
	return KeyRow{Keys: strings.ToUpper(verbTable[verb].key), Does: does}
}
