package config

import (
	"fmt"
	"path/filepath"
)

type Config struct {
	DataDir           string
	DatabaseURL       string
	ClaudeProjectsDir string
	ClaudeUserConfig  string
	MaxAgents         int
	MaxVerifies       int
	Port              int
	AgentCommand      []string
	MaxTurns          int
	// SpendLimit5h is the five-hour usage percentage that stops new spawns; 0 disables the limit.
	SpendLimit5h     int
	BoardPollSeconds int
}

const (
	defaultPort             = 7777
	defaultMaxAgents        = 1
	defaultMaxVerifies      = 1
	DefaultBoardPollSeconds = 5
)

var defaultAgentCommand = []string{
	"claude", "-p", "{prompt}",
	"--output-format", "stream-json", "--verbose",
	"--settings", "{settings}",
	"--append-system-prompt-file", "{system_prompt}",
	"--permission-mode", "auto",
	"--strict-mcp-config",
	"--mcp-config", "{mcp_config}",
	"--model", "{model}",
	"--effort", "{effort}",
	"{tools}",
	"{session}",
}

func Load(env Env) (Config, error) {
	path, err := Path(env)
	if err != nil {
		return Config{}, err
	}
	f, err := decodeFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg, err := resolve(f, env)
	if err != nil {
		return Config{}, fmt.Errorf("config %s: %w", path, err)
	}
	return cfg, nil
}

func Path(env Env) (string, error) {
	dir, err := ResolveDataDir(env)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

func CheckoutPath(dataDir, fullName string) string {
	return filepath.Join(dataDir, reposDirName, filepath.FromSlash(fullName))
}
