package settings

import "github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"

// Owner holds the owner's overrides; None means config.toml applies.
type Owner struct {
	MaxAgents   option.Option[int]
	MaxVerifies option.Option[int]
}
