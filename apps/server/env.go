package server

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
)

type Env = config.Env

func EnvFrom(lookup func(string) string) (Env, error) {
	env, err := config.EnvFrom(lookup)
	if err != nil {
		return Env{}, fmt.Errorf("read environment: %w", err)
	}
	return env, nil
}
