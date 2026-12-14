package server

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
)

type (
	Env    = config.Env
	Config = config.Config
)

func LoadConfig(path string, env Env) (Config, error) {
	cfg, err := config.Load(path, env)
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}

func EnvFrom(lookup func(string) string) (Env, error) {
	env, err := config.EnvFrom(lookup)
	if err != nil {
		return Env{}, fmt.Errorf("read environment: %w", err)
	}
	return env, nil
}
