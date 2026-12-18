package settings

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

// Owner holds the owner's overrides; None means config.toml applies.
type Owner struct {
	MaxAgents      option.Option[int]
	MaxCommands    option.Option[int]
	SpendLimit5h   option.Option[int]
	FollowUpModel  option.Option[string]
	FollowUpEffort option.Option[workflow.Effort]
	Plan           option.Option[spend.Plan]
}

func (o Owner) With(k Key, raw string) (Owner, error) {
	d, ok := Lookup(k)
	if !ok || d.Source != SourceOwner {
		return o, apperr.Invalid(fmt.Sprintf("%s cannot be changed here", k))
	}
	switch k {
	case FollowUpModel:
		if !slices.Contains(config.AgentModels(), raw) {
			return o, apperr.Invalid(fmt.Sprintf("%s is not an offered model", raw))
		}
		o.FollowUpModel = option.Some(raw)
		return o, nil
	case FollowUpEffort:
		e, err := workflow.ParseEffort(raw)
		if err != nil {
			return o, apperr.Invalid(fmt.Sprintf("%s must be low, medium, high or max", d.Label))
		}
		o.FollowUpEffort = option.Some(e)
		return o, nil
	case SubscriptionPlan:
		p, ok := spend.ParsePlan(raw)
		if !ok {
			return o, apperr.Invalid(fmt.Sprintf("%s must be Pro, Max 5x or Max 20x", d.Label))
		}
		o.Plan = option.Some(p)
		return o, nil
	case MaxAgents, MaxCommands, SpendLimit5h:
		n, err := strconv.Atoi(raw)
		if err != nil {
			return o, apperr.Invalid(fmt.Sprintf("%s must be a whole number", d.Label))
		}
		if n < d.Min || n > d.Max {
			return o, apperr.Invalid(fmt.Sprintf("%s must be between %d and %d", d.Label, d.Min, d.Max))
		}
		return o.setInt(k, option.Some(n)), nil
	case AgentCommand, GitHubLogin, SpendFiveHour, SpendWeekly:
	}
	return o, apperr.Invalid(fmt.Sprintf("%s cannot be changed here", k))
}

func (o Owner) Without(k Key) Owner {
	switch k {
	case FollowUpModel:
		o.FollowUpModel = option.None[string]()
	case FollowUpEffort:
		o.FollowUpEffort = option.None[workflow.Effort]()
	case SubscriptionPlan:
		o.Plan = option.None[spend.Plan]()
	case MaxAgents, MaxCommands, SpendLimit5h:
		o = o.setInt(k, option.None[int]())
	case AgentCommand, GitHubLogin, SpendFiveHour, SpendWeekly:
	}
	return o
}

func (o Owner) Get(k Key) option.Option[string] {
	switch k {
	case MaxAgents:
		return intText(o.MaxAgents)
	case MaxCommands:
		return intText(o.MaxCommands)
	case SpendLimit5h:
		return intText(o.SpendLimit5h)
	case FollowUpModel:
		return o.FollowUpModel
	case FollowUpEffort:
		if e, ok := o.FollowUpEffort.Get(); ok {
			return option.Some(string(e))
		}
	case SubscriptionPlan:
		if p, ok := o.Plan.Get(); ok {
			return option.Some(string(p))
		}
	case AgentCommand, GitHubLogin, SpendFiveHour, SpendWeekly:
	}
	return option.None[string]()
}

func intText(n option.Option[int]) option.Option[string] {
	if v, ok := n.Get(); ok {
		return option.Some(strconv.Itoa(v))
	}
	return option.None[string]()
}

func (o Owner) setInt(k Key, v option.Option[int]) Owner {
	switch k {
	case MaxAgents:
		o.MaxAgents = v
	case MaxCommands:
		o.MaxCommands = v
	case SpendLimit5h:
		o.SpendLimit5h = v
	case FollowUpModel, FollowUpEffort, SubscriptionPlan, AgentCommand, GitHubLogin, SpendFiveHour, SpendWeekly:
	}
	return o
}
