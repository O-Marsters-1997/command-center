// Package settings is the registry of every setting the Settings page can show.
package settings

import (
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

type Key string

const (
	AgentCommand Key = "agent_command"
	MaxAgents    Key = "max_agents"
	MaxCommands  Key = "max_commands"
	GitHubLogin  Key = "github.login"

	SpendLimit5h     Key = "spend_limit_5h"
	SubscriptionPlan Key = "subscription_plan"
	SpendFiveHour    Key = "spend.five_hour"
	SpendWeekly      Key = "spend.weekly"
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
		{ID: SectionAgents, Label: "Agents", Icon: "agent", NavGroup: "Agents and AI"},
		{ID: SectionUsage, Label: "Usage limits", Icon: "gauge", NavGroup: "Agents and AI"},
		{ID: SectionAccount, Label: "Account", Icon: "user", NavGroup: "Set up"},
	}
	Registry = []Def{
		{
			Key: MaxAgents, Section: SectionAgents, Group: "Running at once", Label: "Agents",
			Help:    "How many agents work tickets at the same time.",
			Control: ControlNumber, Source: SourceOwner, Slider: true, Min: 1, Max: 12,
			Keywords: []string{"concurrency", "parallel", "slots", "agents"},
		},
		{
			Key: MaxCommands, Section: SectionAgents, Group: "Running at once", Label: "Commands",
			Help:    "How many commands run at the same time.",
			Control: ControlNumber, Source: SourceOwner, Slider: true, Min: 1, Max: 6,
			Keywords: []string{"concurrency", "parallel", "checks"},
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
			Key: AgentCommand, Section: SectionAgents, Group: "Agent CLIs", Label: "Claude Code",
			Help:    "From agent_command in config.toml.",
			Control: ControlReadonly, Source: SourceConfig, Mono: true,
			Keywords: []string{"harness", "command", "argv", "claude"},
		},
		{
			Key: SubscriptionPlan, Section: SectionUsage, Group: "Subscription", Label: "Plan",
			Help:    "Estimates the weekly share of spend until enough readings have been fitted.",
			Control: ControlSelect, Source: SourceOwner, Options: planOptions(),
			Keywords: []string{"plan", "subscription", "pro", "max", "weekly", "spend"},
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

func planOptions() []string {
	var out []string
	for _, p := range spend.Plans() {
		out = append(out, string(p))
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
