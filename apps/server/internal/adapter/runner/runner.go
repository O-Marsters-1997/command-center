package runner

import (
	"context"
	"os"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
)

type Runner interface {
	Spawn(ctx context.Context, cfg SpawnConfig) (SpawnResult, error)
	Liveness(pgid int, wantStart, now time.Time) (bool, error)
	Cancel(pgid int) error
	Reap(pid int) (exitCode int, ok bool)
}

type Effort string

type SpawnConfig struct {
	AgentCommand     []string
	WorktreePath     string
	SettingsPath     string
	SystemPromptPath string
	MCPConfigPath    string
	Model            string
	Effort           option.Option[Effort]
	Tools            []string
	Prompt           string
	PromptPath       string
	SessionID        string
	Resume           bool
	LogFile          *os.File
	Env              []string
	OnExit           func()
}

type SpawnResult struct {
	Pid int
}

type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type Process struct {
	Zombie  bool
	Elapsed time.Duration
}

type ProcessTable interface {
	Lookup(pid int) (p Process, found bool, err error)
}

// ProcessRunner runs agent processes on Unix.
type ProcessRunner struct {
	Clock     Clock
	Processes ProcessTable
	Argv      func(SpawnConfig) []string
	Environ   func([]string) []string
}

const SpawnedRunEnv = "CCX_SPAWNED_RUN"
