package derive

import (
	"fmt"
	"maps"
	"slices"
)

type stateSpec struct {
	name      string
	label     string
	glyph     GlyphWord
	stage     Stage
	lifecycle Lifecycle
	verbs     []Verb

	primary Verb
}

var stateInfo = map[State]stateSpec{
	Blocked: {
		name: "blocked", label: "Blocked", glyph: GlyphBlocked, lifecycle: LifecycleBlocked, stage: StageBlocked,
		verbs: []Verb{VerbLaunch},
	},
	Ready: {
		name: "ready", label: "Ready to launch", glyph: GlyphReady, lifecycle: LifecycleReady, stage: StageReady,
		verbs: []Verb{VerbLaunch},
	},
	Queued: {
		name: "queued", label: "Queued", glyph: GlyphPending, lifecycle: LifecycleReady, stage: StageReady,
		verbs: []Verb{VerbCancel},
	},
	Running: {
		name: "running", label: "Agent running", glyph: GlyphRunning, lifecycle: LifecycleBuilding, stage: StageWorking,
		verbs: []Verb{VerbKill, VerbFollowUp},
	},
	Failed: {
		name: "failed", label: "Failed", glyph: GlyphFailed, lifecycle: LifecycleBuilding, stage: StageWorking,
		verbs: []Verb{VerbReRun, VerbFollowUp}, primary: VerbReRun,
	},
	PushPending: {
		name: "push_pending", label: "Waiting to push", glyph: GlyphPending, lifecycle: LifecycleBuilt, stage: StageWorking,
	},
	AwaitingPR: {
		name: "awaiting_pr", label: "Awaiting raise", glyph: GlyphAttention,
		lifecycle: LifecycleAwaitingRaise, stage: StagePR,
		verbs: []Verb{VerbRaise, VerbFollowUp, VerbReRun}, primary: VerbRaise,
	},
	Checking: {
		name: "checking", label: "Waiting on checks", glyph: GlyphChecking, lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbReRun, VerbFollowUp},
	},
	NeedsYou: {
		name: "needs_you", label: "Needs you", glyph: GlyphAttention, lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbReRun, VerbFollowUp, VerbKill, VerbAdoptHead},
	},
	PushFailed: {
		name: "push_failed", label: "Push failed", glyph: GlyphFailed, lifecycle: LifecycleBuilt, stage: StageWorking,
		verbs: []Verb{VerbRetryPush, VerbReRun, VerbFollowUp}, primary: VerbRetryPush,
	},
	ReviewMe: {
		name: "review_me", label: "Ready for review", glyph: GlyphAttention, lifecycle: LifecycleInReview, stage: StageReview,
		verbs: []Verb{VerbFollowUp},
	},
	PRMerged: {
		name: "merged", label: "Merged", glyph: GlyphDone, lifecycle: LifecycleSettled, stage: StageMerged,
		verbs: []Verb{VerbRemoveWorktree},
	},
	Withdrawn: {
		name: "withdrawn", label: "PR closed", glyph: GlyphFailed, lifecycle: LifecycleSettled,
		verbs: []Verb{VerbReRun, VerbFollowUp, VerbRemoveWorktree},
	},
	IssueClosed: {
		name: "issue_closed", label: "Issue closed", glyph: GlyphFailed, lifecycle: LifecycleSettled,
		verbs: []Verb{VerbReRun, VerbFollowUp, VerbRemoveWorktree},
	},
	Cancelled: {
		name: "cancelled", label: "Cancelled", glyph: GlyphReady, lifecycle: LifecycleReady,
		verbs: []Verb{VerbLaunch},
	},
	BaseMoved: {
		name: "base_moved", label: "Base moved", glyph: GlyphPending, lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbRefresh, VerbReRun, VerbFollowUp}, primary: VerbRefresh,
	},
	CIFailed: {
		name: "ci_failed", label: "Checks failing", glyph: GlyphFailed, lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbReRun, VerbFollowUp, VerbAdoptHead},
	},
	RefreshConflicted: {
		name: "refresh_conflicted", label: "Refresh conflicted", glyph: GlyphFailed,
		lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbAbort},
	},
	ConflictsWithMain: {
		name: "conflicts_with_main", label: "Conflicts with main", glyph: GlyphFailed,
		lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbRefresh}, primary: VerbRefresh,
	},
	VerificationFailed: {
		name: "verification_failed", label: "Verification failed", glyph: GlyphFailed,
		lifecycle: LifecycleBuilt, stage: StageWorking,
		verbs: []Verb{VerbRetryPush, VerbReRun, VerbFollowUp},
	},
	WaitingOnProducerDeploy: {
		name: "waiting_on_producer_deploy", label: "Waiting on deploy", glyph: GlyphBlocked,
		lifecycle: LifecycleInReview, stage: StagePR,
		verbs: []Verb{VerbReRun, VerbFollowUp},
	},
	AwaitingInput: {
		name: "awaiting_input", label: "Asked you a question", glyph: GlyphAttention,
		lifecycle: LifecycleBuilding, stage: StageWorking,
		verbs: []Verb{VerbFollowUp, VerbReRun}, primary: VerbFollowUp,
	},
	PushRefused: {
		name: "push_refused", label: "Push refused", glyph: GlyphAttention, lifecycle: LifecycleBuilt, stage: StageWorking,
		verbs: []Verb{VerbRetryPush, VerbReRun, VerbFollowUp},
	},
	Verifying: {
		name: "verifying", label: "Verifying", glyph: GlyphRunning, lifecycle: LifecycleBuilding, stage: StageWorking,
	},
	WaitingToVerify: {
		name: "waiting_to_verify", label: "Waiting to verify", glyph: GlyphPending,
		lifecycle: LifecycleBuilding, stage: StageWorking,
	},
	Built: {
		name: "built", label: "Built", glyph: GlyphPending, lifecycle: LifecycleBuilt, stage: StageWorking,
	},
	Parked: {
		name: "parked", label: "Parked", glyph: GlyphAttention, lifecycle: LifecycleParked, stage: StagePR,
		verbs: []Verb{VerbReRun, VerbFollowUp},
	},
}

var unknownSpec = stateSpec{name: "unknown", label: "Unknown", glyph: GlyphFailed}

func (s State) spec() stateSpec {
	if info, ok := stateInfo[s]; ok {
		return info
	}
	return unknownSpec
}

func (s State) String() string { return s.spec().name }

func (s State) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

func (s State) FailingChecks() bool { return s == CIFailed || s == Parked }

func (s State) Label() string { return s.spec().label }

func (s State) Glyph() GlyphWord { return s.spec().glyph }

func (s State) Stage() Stage { return s.spec().stage }

func (s State) Lifecycle() Lifecycle { return s.spec().lifecycle }

func Verbs(s State) []Verb {
	return slices.Clone(stateInfo[s].verbs)
}

func Primary(s State) Verb { return s.spec().primary }

func AllStates() []State {
	return slices.Sorted(maps.Keys(stateInfo))
}

func ParseState(s string) (State, error) {
	for state, info := range stateInfo {
		if info.name == s {
			return state, nil
		}
	}
	return StateUnknown, fmt.Errorf("unknown state %q", s)
}
