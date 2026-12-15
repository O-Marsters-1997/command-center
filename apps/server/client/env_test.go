package client_test

import (
	"errors"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
)

func TestRefuseSpawned(t *testing.T) {
	t.Parallel()

	if err := client.RefuseSpawned(func(string) string { return "" }); err != nil {
		t.Errorf("RefuseSpawned(unset) = %v, want nil", err)
	}
	err := client.RefuseSpawned(func(k string) string {
		if k == client.SpawnedRunEnv {
			return "1"
		}
		return ""
	})
	var cerr *client.Error
	if !errors.As(err, &cerr) || cerr.Code != client.ExitRefused {
		t.Errorf("RefuseSpawned(set) = %v, want a refused error", err)
	}
}

func TestSpawnedRunEnv_matchesRunner(t *testing.T) {
	t.Parallel()

	if client.SpawnedRunEnv != runner.SpawnedRunEnv {
		t.Errorf("client.SpawnedRunEnv = %q, runner sets %q", client.SpawnedRunEnv, runner.SpawnedRunEnv)
	}
}
