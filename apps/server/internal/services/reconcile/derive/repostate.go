package derive

import (
	"fmt"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
)

type MergeSettings = repo.MergeSettings

func RepoRefusal(s MergeSettings) (kind RefusalKind, reason string) { return repo.Refusal(s) }

type RepoStatus struct {
	Name        string
	Phase       RepoPhase
	RefusalKind RefusalKind
	Refusal     string
}

func NextRepoStatus(current RepoStatus, obs Observation) RepoStatus {
	switch {
	case current.Phase == RepoCloning:
		return current
	case current.Phase == RepoRefused && current.RefusalKind != RefusalSettingsParse:
		return current
	}
	if reason, bad := obs.SettingsErrors[current.Name]; bad {
		return RepoStatus{Name: current.Name, Phase: RepoRefused, RefusalKind: RefusalSettingsParse, Refusal: reason}
	}
	if _, clean := obs.Settings[current.Name]; clean && current.Phase == RepoRefused {
		return RepoStatus{Name: current.Name, Phase: RepoReady}
	}
	return current
}

func NormaliseRemote(url string) string { return repo.NormaliseRemote(url) }

func FullName(remote string) (string, error) {
	name, err := repo.FullName(remote)
	if err != nil {
		return "", fmt.Errorf("full name: %w", err)
	}
	return name, nil
}
