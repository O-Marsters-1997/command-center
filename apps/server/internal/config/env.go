package config

import (
	"errors"
	"path/filepath"
	"runtime"
)

const AgentModel = "claude-sonnet-5-5"

func AgentModels() []string { return []string{AgentModel, "opus", "sonnet", "haiku"} }

type Env struct {
	DataDir       string
	DatabaseURL   string
	AgentCommand  string
	Home          string
	UserConfigDir string
	Domain        string
}

const AgentCommandEnv = "CC_AGENT_COMMAND"

func EnvFrom(lookup func(string) string) (Env, error) {
	home := lookup("HOME")
	if home == "" {
		return Env{}, errors.New("HOME is not set")
	}
	configDir := lookup("XDG_CONFIG_HOME")
	switch {
	case configDir != "":
	case runtime.GOOS == "darwin":
		configDir = filepath.Join(home, "Library", "Application Support")
	default:
		configDir = filepath.Join(home, ".config")
	}
	return Env{
		DataDir:       lookup("CC_DATA_DIR"),
		DatabaseURL:   lookup("CC_DATABASE_URL"),
		AgentCommand:  lookup(AgentCommandEnv),
		Home:          home,
		UserConfigDir: configDir,
		Domain:        lookup("CC_DOMAIN"),
	}, nil
}
