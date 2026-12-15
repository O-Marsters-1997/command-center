package settings

import (
	"fmt"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

// Owner holds the owner's overrides; None means config.toml applies.
type Owner struct {
	MaxAgents    option.Option[int]
	MaxVerifies  option.Option[int]
	SpendLimit5h option.Option[int]
}

func (o Owner) With(k Key, raw string) (Owner, error) {
	d, ok := Lookup(k)
	if !ok || d.Source != SourceOwner {
		return o, apperr.Invalid(fmt.Sprintf("%s cannot be changed here", k))
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return o, apperr.Invalid(fmt.Sprintf("%s must be a whole number", d.Label))
	}
	if n < d.Min || n > d.Max {
		return o, apperr.Invalid(fmt.Sprintf("%s must be between %d and %d", d.Label, d.Min, d.Max))
	}
	return o.set(k, option.Some(n)), nil
}

func (o Owner) Without(k Key) Owner { return o.set(k, option.None[int]()) }

func (o Owner) Get(k Key) option.Option[int] {
	switch k {
	case MaxAgents:
		return o.MaxAgents
	case MaxVerifies:
		return o.MaxVerifies
	case SpendLimit5h:
		return o.SpendLimit5h
	}
	return option.None[int]()
}

func (o Owner) set(k Key, v option.Option[int]) Owner {
	switch k {
	case MaxAgents:
		o.MaxAgents = v
	case MaxVerifies:
		o.MaxVerifies = v
	case SpendLimit5h:
		o.SpendLimit5h = v
	}
	return o
}
