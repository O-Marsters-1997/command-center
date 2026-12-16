package config

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/BurntSushi/toml"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
)

type fileConfig struct {
	DatabaseURL       string   `toml:"database_url"`
	ClaudeProjectsDir string   `toml:"claude_projects_dir"`
	MaxAgents         int      `toml:"max_agents"`
	MaxVerifies       int      `toml:"max_verifies"`
	Port              int      `toml:"port"`
	AgentCommand      []string `toml:"agent_command"`
	MaxTurns          int      `toml:"max_turns"`
	SpendLimit5h      int      `toml:"spend_limit_5h"`
	BoardPollSeconds  int      `toml:"board_poll_seconds"`
	Domain            string   `toml:"domain"`
}

func decodeFile(path string) (fileConfig, error) {
	f := fileConfig{
		Port: defaultPort, MaxAgents: defaultMaxAgents, MaxVerifies: defaultMaxVerifies,
		BoardPollSeconds: DefaultBoardPollSeconds,
		AgentCommand:     slices.Clone(claude.DefaultCommand),
	}
	md, err := toml.DecodeFile(path, &f)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return f, nil
	case err != nil:
		return fileConfig{}, fmt.Errorf("read config %s: %w", path, err)
	case md.IsDefined("data_dir"):
		return fileConfig{}, fmt.Errorf("read config %s: data_dir is not a config key; set CC_DATA_DIR", path)
	}
	return f, nil
}

func resolve(f fileConfig, env Env) (Config, error) {
	dataDir, err := ResolveDataDir(env)
	if err != nil {
		return Config{}, fmt.Errorf("resolve data dir: %w", err)
	}
	claudeProjectsDir, err := ResolveClaudeProjectsDir(f.ClaudeProjectsDir, env)
	if err != nil {
		return Config{}, fmt.Errorf("resolve claude projects dir: %w", err)
	}
	argv, err := agentCommandFrom(f.AgentCommand, env)
	if err != nil {
		return Config{}, fmt.Errorf("apply agent command env: %w", err)
	}
	cfg := Config{
		DataDir:           dataDir,
		DatabaseURL:       resolveDatabaseURL(f.DatabaseURL, env),
		ClaudeProjectsDir: claudeProjectsDir,
		ClaudeUserConfig:  filepath.Join(env.Home, ".claude.json"),
		MaxAgents:         f.MaxAgents,
		MaxVerifies:       f.MaxVerifies,
		Port:              f.Port,
		AgentCommand:      argv,
		MaxTurns:          f.MaxTurns,
		SpendLimit5h:      f.SpendLimit5h,
		BoardPollSeconds:  f.BoardPollSeconds,
		Domain:            cmp.Or(f.Domain, env.Domain),
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	if cfg.MaxTurns > 0 && len(cfg.AgentCommand) > 0 {
		cfg.AgentCommand = append(slices.Clone(cfg.AgentCommand), "--max-turns", strconv.Itoa(cfg.MaxTurns))
	}
	return cfg, nil
}

func agentCommandFrom(configured []string, env Env) ([]string, error) {
	if env.AgentCommand == "" {
		return configured, nil
	}
	var argv []string
	if err := json.Unmarshal([]byte(env.AgentCommand), &argv); err != nil {
		return nil, fmt.Errorf("%s is not a JSON array of strings: %w", AgentCommandEnv, err)
	}
	if len(argv) == 0 {
		return nil, fmt.Errorf("%s is an empty array", AgentCommandEnv)
	}
	return argv, nil
}

var requiredAgentCommandParts = []string{"--permission-mode", "{system_prompt}", "{model}"}

// MissingKeyError identifies a required agent command part that was omitted.
type MissingKeyError struct{ Key string }

func (e *MissingKeyError) Error() string {
	return fmt.Sprintf("agent_command lacks %s, which every run needs", e.Key)
}

func (e *MissingKeyError) Is(target error) bool {
	other, ok := target.(*MissingKeyError)
	return ok && e.Key == other.Key
}

// InvalidValueError identifies a config key whose supplied value is invalid.
type InvalidValueError struct {
	Key string
	Err error
}

func (e *InvalidValueError) Error() string { return fmt.Sprintf("%s: %v", e.Key, e.Err) }
func (e *InvalidValueError) Unwrap() error { return e.Err }
func (e *InvalidValueError) Is(target error) bool {
	other, ok := target.(*InvalidValueError)
	return ok && e.Key == other.Key
}

func (c Config) validate() error {
	var errs []error
	if c.Port < 1 || c.Port > 65535 {
		errs = append(errs, &InvalidValueError{Key: "port", Err: fmt.Errorf("must be 1 to 65535, got %d", c.Port)})
	}
	if c.MaxAgents < 1 {
		errs = append(errs, &InvalidValueError{Key: "max_agents", Err: fmt.Errorf("must be at least 1, got %d", c.MaxAgents)})
	}
	if c.MaxVerifies < 1 {
		err := fmt.Errorf("must be at least 1, got %d", c.MaxVerifies)
		errs = append(errs, &InvalidValueError{Key: "max_verifies", Err: err})
	}
	if c.SpendLimit5h < 0 || c.SpendLimit5h > 100 {
		errs = append(errs, &InvalidValueError{
			Key: "spend_limit_5h", Err: fmt.Errorf("must be 0 to 100, got %d", c.SpendLimit5h),
		})
	}
	if c.BoardPollSeconds < 1 {
		errs = append(errs, &InvalidValueError{
			Key: "board_poll_seconds", Err: fmt.Errorf("must be at least 1, got %d", c.BoardPollSeconds),
		})
	}
	if c.MaxTurns < 0 {
		errs = append(errs, &InvalidValueError{Key: "max_turns", Err: fmt.Errorf("must not be negative, got %d", c.MaxTurns)})
	}
	if len(c.AgentCommand) > 0 {
		for _, part := range requiredAgentCommandParts {
			if !slices.Contains(c.AgentCommand, part) {
				errs = append(errs, &MissingKeyError{Key: part})
			}
		}
	}
	return errors.Join(errs...)
}
