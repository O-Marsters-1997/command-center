package client

import "fmt"

const SpawnedRunEnv = "CCX_SPAWNED_RUN"

func RefuseSpawned(getenv func(string) string) error {
	if getenv(SpawnedRunEnv) == "" {
		return nil
	}
	return &Error{Code: ExitRefused, Message: fmt.Sprintf("ccx is not available to spawned runs (%s is set)", SpawnedRunEnv)}
}

type LaunchPauseOutput struct {
	Paused bool `json:"paused"`
}
