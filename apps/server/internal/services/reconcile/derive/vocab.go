package derive

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/repo"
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
	VerbFollowUp       Verb = "follow-up"
	VerbImport         Verb = "import"
	VerbTrack          Verb = "track"
	VerbRaise          Verb = "raise"
	VerbAdoptHead      Verb = "adopt-head"
	VerbRefreshRepo    Verb = "refresh-repo"
	VerbQuestion       Verb = "question"
	VerbChecks         Verb = "checks"
	VerbPush           Verb = "push"
	VerbMerge          Verb = "merge"
	VerbArm            Verb = "arm"
	VerbTakeOver       Verb = "take-over"
	VerbHandBack       Verb = "hand-back"
	VerbPauseLaunch    Verb = "pause-launch"
	VerbResumeLaunch   Verb = "resume-launch"

	VerbApprovePlan        Verb = "approve-plan"
	VerbRequestPlanChanges Verb = "request-plan-changes"
	VerbDiscardPlan        Verb = "discard-plan"
)

type RunKind string

const (
	RunKindUnknown  RunKind = ""
	RunKindAgent    RunKind = "agent"
	RunKindFollowUp RunKind = "follow_up"
	RunKindCommand  RunKind = "command"
	RunKindVerify   RunKind = "verify"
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
		VerbRefresh, VerbAbort, VerbFollowUp, VerbImport, VerbTrack,
		VerbRaise, VerbAdoptHead, VerbRefreshRepo,
		VerbTakeOver, VerbHandBack, VerbPauseLaunch, VerbResumeLaunch,
		VerbApprovePlan, VerbRequestPlanChanges, VerbDiscardPlan,
	}
	reportedVerbs = []Verb{VerbQuestion, VerbChecks, VerbPush, VerbMerge, VerbArm}
	allRunKinds   = []RunKind{RunKindAgent, RunKindFollowUp, RunKindCommand, RunKindVerify}
)

func AllStages() []Stage { return slices.Clone(allStages) }

func AllVerbs() []Verb { return slices.Clone(allVerbs) }

func ReportedVerbs() []Verb { return slices.Clone(reportedVerbs) }

func AllRunKinds() []RunKind { return slices.Clone(allRunKinds) }

func AllRefusalKinds() []RefusalKind { return repo.AllRefusalKinds() }

func (k RunKind) Steerable() bool { return k == RunKindAgent || k == RunKindFollowUp }

func (k RunKind) StartsSession() bool { return k.Steerable() }

func (k RunKind) TakesSystemPrompt() bool { return k == RunKindAgent }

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

func (v Verb) MarshalJSON() ([]byte, error) {
	if v == VerbUnknown {
		return []byte("null"), nil
	}
	return []byte(strconv.Quote(string(v))), nil
}

func (v Verb) IsRowVerb() bool {
	switch v {
	case VerbKill, VerbReRun, VerbRetryPush, VerbRemoveWorktree, VerbCancel,
		VerbRefresh, VerbAbort, VerbFollowUp, VerbRaise, VerbAdoptHead,
		VerbTakeOver, VerbHandBack:
		return true
	case VerbUnknown, VerbLaunch, VerbImport, VerbTrack, VerbRefreshRepo, VerbPauseLaunch, VerbResumeLaunch,
		VerbApprovePlan, VerbRequestPlanChanges, VerbDiscardPlan,
		VerbQuestion, VerbChecks, VerbPush, VerbMerge, VerbArm:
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
