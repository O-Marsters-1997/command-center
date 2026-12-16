package client

import "fmt"

const SpawnedRunEnv = "CCX_SPAWNED_RUN"

func RefuseSpawned(getenv func(string) string) error {
	if getenv(SpawnedRunEnv) == "" {
		return nil
	}
	msg := fmt.Sprintf("ccx is not available to spawned runs (%s is set)", SpawnedRunEnv)
	return &Error{Code: ExitRefused, Message: msg}
}

type LaunchPauseOutput struct {
	Paused bool `json:"paused"`
}
