// Package settings is the registry of every setting the Settings page can show.
package settings

import "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"

type Key string

const (
	AgentCommand Key = "agent_command"
	MaxAgents    Key = "max_agents"
	MaxVerifies  Key = "max_verifies"
	GitHubLogin  Key = "github.login"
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
			Key: AgentCommand, Section: SectionAgents, Group: "Harness", Label: "Claude Code",
			Help:    "Set by agent_command in config.toml. Changes apply on restart.",
			Control: ControlReadonly, Source: SourceConfig, Mono: true,
			Keywords: []string{"harness", "command", "argv", "claude"},
		},
		{
			Key: GitHubLogin, Section: SectionAccount, Group: "GitHub", Label: "Signed in as",
			Help:    "Issues, PRs and checks are read with your gh login. Change it with gh auth login.",
			Control: ControlReadonly, Source: SourceLive,
			Keywords: []string{"github", "gh", "login", "user"},
		},
	}
)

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
	return base
}
