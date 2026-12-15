// Package settings is the registry of every setting the Settings page can show.
package settings

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

type Key string

const (
	AgentCommand Key = "agent_command"
	MaxAgents    Key = "max_agents"
	MaxVerifies  Key = "max_verifies"
	GitHubLogin  Key = "github.login"

	SpendLimit5h  Key = "spend_limit_5h"
	SpendFiveHour Key = "spend.five_hour"
	SpendWeekly   Key = "spend.weekly"
)

type Control string

const (
	ControlToggle   Control = "toggle"
	ControlSelect   Control = "select"
	ControlNumber   Control = "number"
	ControlText     Control = "text"
	ControlReadonly Control = "readonly"
	ControlMeter    Control = "meter"
)

type Source string

const (
	SourceOwner  Source = "owner"
	SourceConfig Source = "config"
	SourceLive   Source = "live"
)

type SectionID string

const (
	SectionAgents  SectionID = "agents"
	SectionUsage   SectionID = "usage"
	SectionAccount SectionID = "account"
)

type Section struct {
	ID       SectionID
	Label    string
	Icon     string
	NavGroup string
}

type Def struct {
	Key      Key
	Section  SectionID
	Group    string
	Label    string
	Help     string
	Control  Control
	Source   Source
	Slider   bool
	Min, Max int
	Unit     string
	Off      string
	Options  []string
	Mono     bool
	Keywords []string
}

var (
	Sections = []Section{
		{ID: SectionAgents, Label: "Agents", Icon: "machine", NavGroup: "Agents and AI"},
		{ID: SectionUsage, Label: "Usage limits", Icon: "chart", NavGroup: "Agents and AI"},
		{ID: SectionAccount, Label: "Account", Icon: "home", NavGroup: "Set up"},
	}
	Registry = []Def{
		{
			Key: MaxAgents, Section: SectionAgents, Group: "Running at once", Label: "Agents",
			Help:    "How many agents work tickets at the same time.",
			Control: ControlNumber, Source: SourceOwner, Slider: true, Min: 1, Max: 12,
			Keywords: []string{"concurrency", "parallel", "slots", "agents"},
		},
		{
			Key: MaxVerifies, Section: SectionAgents, Group: "Running at once", Label: "Verify runs",
			Help:    "How many verify runs go at the same time.",
			Control: ControlNumber, Source: SourceOwner, Slider: true, Min: 1, Max: 6,
			Keywords: []string{"concurrency", "parallel", "verify", "checks"},
		},
		{
			Key: FollowUpModel, Section: SectionAgents, Group: "Follow-up defaults", Label: "Model",
			Help:    "The model a follow-up starts on. A ticket's own choice still wins.",
			Control: ControlSelect, Source: SourceOwner, Options: config.AgentModels(),
			Keywords: []string{"follow-up", "model", "composer", "default"},
		},
		{
			Key: FollowUpEffort, Section: SectionAgents, Group: "Follow-up defaults", Label: "Effort",
			Help:    "The effort a follow-up starts on. A ticket's own choice still wins.",
			Control: ControlSelect, Source: SourceOwner, Options: effortOptions(),
			Keywords: []string{"follow-up", "effort", "composer", "default"},
		},
		{
			Key: AgentCommand, Section: SectionAgents, Group: "Harness", Label: "Claude Code",
			Help:    "Set by agent_command in config.toml. Changes apply on restart.",
			Control: ControlReadonly, Source: SourceConfig, Mono: true,
			Keywords: []string{"harness", "command", "argv", "claude"},
		},
		{
			Key: SpendFiveHour, Section: SectionUsage, Group: "Usage windows", Label: "Five-hour window",
			Help:    "How much of the five-hour window is used.",
			Control: ControlMeter, Source: SourceLive, Unit: "%",
			Keywords: []string{"usage", "window", "five-hour", "limit"},
		},
		{
			Key: SpendWeekly, Section: SectionUsage, Group: "Usage windows", Label: "Weekly window",
			Help:    "How much of the weekly window is used.",
			Control: ControlMeter, Source: SourceLive, Unit: "%",
			Keywords: []string{"usage", "window", "weekly", "limit"},
		},
		{
			Key: SpendLimit5h, Section: SectionUsage, Group: "Pause launching", Label: "Pause launching at",
			Help:    "Stop launching when the five-hour window reaches this. Running agents finish their turn.",
			Control: ControlNumber, Source: SourceOwner, Slider: true, Min: 0, Max: 100, Unit: "%", Off: "Off",
			Keywords: []string{"pause", "usage", "spend", "limit", "five-hour"},
		},
		{
			Key: GitHubLogin, Section: SectionAccount, Group: "GitHub", Label: "Signed in as",
			Help:    "Issues, PRs and checks are read with your gh login. Change it with gh auth login.",
			Control: ControlReadonly, Source: SourceLive,
			Keywords: []string{"github", "gh", "login", "user"},
		},
	}
)

func effortOptions() []string {
	var out []string
	for _, e := range workflow.AllEfforts() {
		out = append(out, string(e))
	}
	return out
}

func Lookup(k Key) (Def, bool) {
	for _, d := range Registry {
		if d.Key == k {
			return d, true
		}
	}
	return Def{}, false
}

// Apply returns base with each owner override laid over it.
func Apply(base derive.Daemon, owner Owner) derive.Daemon {
	base.MaxAgents = owner.MaxAgents.UnwrapOr(base.MaxAgents)
	base.MaxVerifies = owner.MaxVerifies.UnwrapOr(base.MaxVerifies)
	base.SpendLimit5h = owner.SpendLimit5h.UnwrapOr(base.SpendLimit5h)
	return base
}
