package derive_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

var stateDecisions = []struct {
	state derive.State
	verbs []derive.Verb
}{
	{state: derive.Blocked, verbs: []derive.Verb{derive.VerbLaunch}},
	{state: derive.Ready, verbs: []derive.Verb{derive.VerbLaunch}},
	{state: derive.Queued, verbs: []derive.Verb{derive.VerbCancel}},
	{state: derive.Running, verbs: []derive.Verb{derive.VerbKill, derive.VerbFollowUp}},
	{state: derive.Failed, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.AwaitingInput, verbs: []derive.Verb{derive.VerbFollowUp, derive.VerbReRun}},
	{state: derive.PushPending},
	{state: derive.AwaitingPR, verbs: []derive.Verb{derive.VerbRaise, derive.VerbFollowUp, derive.VerbReRun}},
	{state: derive.Checking, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.NeedsYou,
		verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp, derive.VerbKill, derive.VerbAdoptHead}},
	{state: derive.PushFailed, verbs: []derive.Verb{derive.VerbRetryPush, derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.ReviewMe, verbs: []derive.Verb{derive.VerbFollowUp}},
	{state: derive.PRMerged, verbs: []derive.Verb{derive.VerbRemoveWorktree}},
	{state: derive.Withdrawn, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp, derive.VerbRemoveWorktree}},
	{state: derive.IssueClosed, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp, derive.VerbRemoveWorktree}},
	{state: derive.Cancelled, verbs: []derive.Verb{derive.VerbLaunch}},
	{state: derive.BaseMoved, verbs: []derive.Verb{derive.VerbRefresh, derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.CIFailed, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp, derive.VerbAdoptHead}},
	{state: derive.RefreshConflicted, verbs: []derive.Verb{derive.VerbResolve, derive.VerbAbort}},
	{state: derive.ConflictsWithMain, verbs: []derive.Verb{derive.VerbRefresh}},
	{state: derive.VerificationFailed, verbs: []derive.Verb{derive.VerbRetryPush, derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.WaitingOnProducerDeploy, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.PushRefused, verbs: []derive.Verb{derive.VerbRetryPush, derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.Parked, verbs: []derive.Verb{derive.VerbReRun, derive.VerbFollowUp}},
	{state: derive.Verifying},
	{state: derive.WaitingToVerify},
	{state: derive.Built},
}

func TestState_Lifecycle(t *testing.T) {
	t.Parallel()

	want := map[derive.State]derive.Lifecycle{
		derive.Blocked: derive.LifecycleBlocked,
		derive.Ready:   derive.LifecycleReady, derive.Queued: derive.LifecycleReady, derive.Cancelled: derive.LifecycleReady,
		derive.Running: derive.LifecycleBuilding, derive.Failed: derive.LifecycleBuilding,
		derive.AwaitingInput: derive.LifecycleBuilding, derive.Verifying: derive.LifecycleBuilding,
		derive.WaitingToVerify: derive.LifecycleBuilding,
		derive.Built:           derive.LifecycleBuilt, derive.PushPending: derive.LifecycleBuilt,
		derive.PushFailed: derive.LifecycleBuilt, derive.PushRefused: derive.LifecycleBuilt,
		derive.VerificationFailed: derive.LifecycleBuilt,
		derive.AwaitingPR:         derive.LifecycleAwaitingRaise,
		derive.Checking:           derive.LifecycleInReview, derive.NeedsYou: derive.LifecycleInReview,
		derive.ReviewMe: derive.LifecycleInReview, derive.BaseMoved: derive.LifecycleInReview,
		derive.CIFailed: derive.LifecycleInReview, derive.RefreshConflicted: derive.LifecycleInReview,
		derive.ConflictsWithMain: derive.LifecycleInReview, derive.WaitingOnProducerDeploy: derive.LifecycleInReview,
		derive.Parked:   derive.LifecycleParked,
		derive.PRMerged: derive.LifecycleSettled, derive.Withdrawn: derive.LifecycleSettled,
		derive.IssueClosed: derive.LifecycleSettled,
	}
	if len(want) != len(derive.AllStates()) {
		t.Fatalf("table covers %d states, AllStates() has %d", len(want), len(derive.AllStates()))
	}
	for _, s := range derive.AllStates() {
		if got := s.Lifecycle(); got != want[s] || !slices.Contains(derive.AllLifecycles(), got) || got.Label() == "" {
			t.Errorf("%s.Lifecycle() = %q, want %q", s, got, want[s])
		}
	}
	if got := derive.AwaitingPR.Label(); got != "Awaiting raise" {
		t.Errorf("AwaitingPR.Label() = %q", got)
	}
}

func TestState_Stage(t *testing.T) {
	t.Parallel()

	want := map[derive.State]derive.Stage{
		derive.Blocked:                 derive.StageBlocked,
		derive.Ready:                   derive.StageReady,
		derive.Queued:                  derive.StageReady,
		derive.Running:                 derive.StageWorking,
		derive.Failed:                  derive.StageWorking,
		derive.PushPending:             derive.StageWorking,
		derive.PushFailed:              derive.StageWorking,
		derive.PushRefused:             derive.StageWorking,
		derive.Verifying:               derive.StageWorking,
		derive.WaitingToVerify:         derive.StageWorking,
		derive.VerificationFailed:      derive.StageWorking,
		derive.AwaitingInput:           derive.StageWorking,
		derive.AwaitingPR:              derive.StagePR,
		derive.Checking:                derive.StagePR,
		derive.CIFailed:                derive.StagePR,
		derive.Parked:                  derive.StagePR,
		derive.BaseMoved:               derive.StagePR,
		derive.ConflictsWithMain:       derive.StagePR,
		derive.RefreshConflicted:       derive.StagePR,
		derive.NeedsYou:                derive.StagePR,
		derive.WaitingOnProducerDeploy: derive.StagePR,
		derive.ReviewMe:                derive.StageReview,
		derive.PRMerged:                derive.StageMerged,
		derive.Withdrawn:               derive.StageNone,
		derive.IssueClosed:             derive.StageNone,
		derive.Cancelled:               derive.StageNone,
		derive.Built:                   derive.StageWorking,
	}
	if len(want) != len(derive.AllStates()) {
		t.Fatalf("table covers %d states, AllStates() has %d", len(want), len(derive.AllStates()))
	}
	for _, s := range derive.AllStates() {
		if got := s.Stage(); got != want[s] {
			t.Errorf("%s.Stage() = %q, want %q", s, got, want[s])
		}
	}
	if got := derive.StateUnknown.Stage(); got != derive.StageNone {
		t.Errorf("StateUnknown.Stage() = %q, want none", got)
	}
}

func TestAllStages(t *testing.T) {
	t.Parallel()

	want := []derive.Stage{
		derive.StageBlocked, derive.StageReady, derive.StageWorking, derive.StagePR, derive.StageReview, derive.StageMerged,
	}
	if diff := cmp.Diff(want, derive.AllStages()); diff != "" {
		t.Errorf("AllStages() mismatch (-want +got):\n%s", diff)
	}
}

func TestVerbs(t *testing.T) {
	t.Parallel()

	if len(stateDecisions) != len(derive.AllStates()) {
		t.Fatalf("table covers %d states, AllStates() has %d", len(stateDecisions), len(derive.AllStates()))
	}
	for _, tt := range stateDecisions {
		t.Run(tt.state.String(), func(t *testing.T) {
			t.Parallel()
			got := derive.Verbs(tt.state)
			if diff := cmp.Diff(tt.verbs, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Verbs(%s) mismatch (-want +got):\n%s", tt.state, diff)
			}
			rowButtons := 0
			for _, v := range got {
				if v != derive.VerbFollowUp {
					rowButtons++
				}
			}
			if rowButtons > 3 {
				t.Errorf("Verbs(%s) = %v, %d row buttons, want at most 3", tt.state, got, rowButtons)
			}
		})
	}
}
