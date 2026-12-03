package plan

import (
	"fmt"
	"slices"

	"github.com/O-Marsters-1997/command-center/internal/kernel/repo"
)

type Verb string

const (
	VerbUnknown        Verb = ""
	VerbLaunch         Verb = "launch"
	VerbKill           Verb = "kill"
	VerbReRun          Verb = "re-run"
	VerbRetryPush      Verb = "retry-push"
	VerbRemoveWorktree Verb = "remove-worktree"
	VerbCancel         Verb = "cancel"
	VerbRefresh        Verb = "refresh"
	VerbAbort          Verb = "abort"
	VerbResolve        Verb = "resolve"
	VerbFollowUp       Verb = "follow-up"
	VerbImport         Verb = "import"
	VerbTrack          Verb = "track"
	VerbRaise          Verb = "raise"
	VerbAdoptHead      Verb = "adopt-head"
)

type RunKind string

const (
	RunKindUnknown  RunKind = ""
	RunKindAgent    RunKind = "agent"
	RunKindFollowUp RunKind = "follow_up"
	RunKindCommand  RunKind = "command"
	RunKindResolve  RunKind = "resolve"
	RunKindVerify   RunKind = "verify"
)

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

type GlyphWord string

const (
	GlyphUnknown   GlyphWord = ""
	GlyphFailed    GlyphWord = "failed"
	GlyphAttention GlyphWord = "attention"
	GlyphRunning   GlyphWord = "running"
	GlyphPending   GlyphWord = "pending"
	GlyphChecking  GlyphWord = "checking"
	GlyphReady     GlyphWord = "ready"
	GlyphBlocked   GlyphWord = "blocked"
	GlyphDone      GlyphWord = "done"
)

type Stage string

const (
	StageNone    Stage = ""
	StageBlocked Stage = "blocked"
	StageReady   Stage = "ready"
	StageWorking Stage = "working"
	StagePR      Stage = "pr"
	StageReview  Stage = "review"
	StageMerged  Stage = "merged"
)

var (
	allStages = []Stage{StageBlocked, StageReady, StageWorking, StagePR, StageReview, StageMerged}
	allVerbs  = []Verb{
		VerbLaunch, VerbKill, VerbReRun, VerbRetryPush, VerbRemoveWorktree, VerbCancel,
		VerbRefresh, VerbAbort, VerbResolve, VerbFollowUp, VerbImport, VerbTrack,
		VerbRaise, VerbAdoptHead,
	}
	allRunKinds = []RunKind{RunKindAgent, RunKindFollowUp, RunKindCommand, RunKindResolve, RunKindVerify}
)

func AllStages() []Stage { return slices.Clone(allStages) }

func AllVerbs() []Verb { return slices.Clone(allVerbs) }

func AllRunKinds() []RunKind { return slices.Clone(allRunKinds) }

func AllRefusalKinds() []RefusalKind { return repo.AllRefusalKinds() }

func (k RunKind) Steerable() bool { return k == RunKindAgent || k == RunKindFollowUp }

func (k RunKind) StartsSession() bool { return k.Steerable() || k == RunKindResolve }

func (k RunKind) TakesSystemPrompt() bool { return k == RunKindAgent || k == RunKindResolve }

func (k RunKind) IsCommand() bool { return k == RunKindCommand || k == RunKindVerify }

func ParseVerb(s string) (Verb, error) { return parseMember("verb", s, allVerbs) }

func ParseRunKind(s string) (RunKind, error) { return parseMember("run kind", s, allRunKinds) }

func ParseRepoPhase(s string) (RepoPhase, error) {
	phase, err := repo.ParsePhase(s)
	if err != nil {
		return repo.PhaseUnknown, fmt.Errorf("parse repo phase: %w", err)
	}
	return phase, nil
}

func ParseRefusalKind(s string) (RefusalKind, error) {
	kind, err := repo.ParseRefusalKind(s)
	if err != nil {
		return repo.RefusalUnknown, fmt.Errorf("parse refusal kind: %w", err)
	}
	return kind, nil
}

func (v Verb) IsRowVerb() bool {
	switch v {
	case VerbKill, VerbReRun, VerbRetryPush, VerbRemoveWorktree, VerbCancel,
		VerbRefresh, VerbAbort, VerbResolve, VerbFollowUp, VerbRaise, VerbAdoptHead:
		return true
	case VerbUnknown, VerbLaunch, VerbImport, VerbTrack:
		return false
	}
	return false
}

func parseMember[T ~string](name, s string, set []T) (T, error) {
	if v := T(s); slices.Contains(set, v) {
		return v, nil
	}
	var zero T
	return zero, fmt.Errorf("unknown %s %q", name, s)
}
