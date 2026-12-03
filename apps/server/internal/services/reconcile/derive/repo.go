package derive

import "github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"

type RepoPhase = repo.Phase

const (
	RepoPhaseUnknown = repo.PhaseUnknown
	RepoCloning      = repo.Cloning
	RepoReady        = repo.Ready
	RepoRefused      = repo.Refused
)

type RefusalKind = repo.RefusalKind

const (
	RefusalUnknown       = repo.RefusalUnknown
	RefusalMergeSettings = repo.RefusalMergeSettings
	RefusalDefaultBranch = repo.RefusalDefaultBranch
	RefusalClone         = repo.RefusalClone
	RefusalSettingsParse = repo.RefusalSettingsParse
)
