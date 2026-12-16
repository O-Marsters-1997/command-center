package derive_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

var noBlockers = derive.Unlock{Unlocked: true, BaseBranch: "main", Reason: "no blockers"}

func TestStatus(t *testing.T) {
	t.Parallel()

	t.Run("before any run", statusBeforeAnyRun)
	t.Run("push pending names the blocker holding the push", statusPushPendingNamesTheBlocker)
	t.Run("cancelled for a member with no run", statusCancelledWithNoRun)
	t.Run("never cancelled once it has run", statusNeverCancelledOnceRun)
	t.Run("latest run outcome", statusLatestRunOutcome)
	t.Run("latest run verdict", statusLatestRunVerdict)
	t.Run("latest run precedence", statusLatestRunPrecedence)
	t.Run("merged outranks a later run's own disposition", statusMergedOverALaterRun)
	t.Run("failed without a merged PR", statusFailedWithoutAMergedPR)
	t.Run("an undisposed run is not failed", statusUndisposedRunNotFailed)
	t.Run("no latest run", statusNoLatestRun)
	t.Run("withdrawn outranks anything once it has run", statusWithdrawnOnceRun)
	t.Run("never withdrawn without a prior run", statusNeverWithdrawnWithoutARun)
	t.Run("blocks on a conflicted base", statusBlocksOnAConflictedBase)
	t.Run("a run outranks a conflicted base", statusRunOverAConflictedBase)
}

func statusBeforeAnyRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		unlock     derive.Unlock
		authorised bool
		want       derive.State
		wantReason derive.Reason
	}{
		{
			name:       "locked and unauthorised derives blocked",
			unlock:     derive.Unlock{Unlocked: false, Reason: "waiting on sandbox://CC-1"},
			want:       derive.Blocked,
			wantReason: "waiting on sandbox://CC-1",
		},
		{
			name:       "unlocked and unauthorised derives ready",
			unlock:     noBlockers,
			want:       derive.Ready,
			wantReason: "no blockers",
		},
		{
			name:       "unlocked and authorised derives queued waiting for a slot",
			unlock:     noBlockers,
			authorised: true,
			want:       derive.Queued,
			wantReason: "waiting for a slot",
		},
		{
			name:       "locked and authorised derives queued naming the blocker",
			unlock:     derive.Unlock{Reason: "blocked by sandbox://CC-1", Blocking: []derive.TicketURL{"sandbox://CC-1"}},
			authorised: true,
			want:       derive.Queued,
			wantReason: "waiting on sandbox://CC-1's PR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state, reason := derive.Status(derive.Facts{Unlock: tt.unlock, Authorised: tt.authorised})
			if state != tt.want {
				t.Errorf("Status(facts) state = %v, want %v", state, tt.want)
			}
			if reason != tt.wantReason {
				t.Errorf("Status(facts) reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}

func statusPushPendingNamesTheBlocker(t *testing.T) {
	t.Parallel()

	run := option.Some(derive.RunFact{Alive: false, Outcome: option.Some(derive.OutcomePush)})
	held := derive.Unlock{Reason: "blocked", Blocking: []derive.TicketURL{"#259"}}

	state, reason := derive.Status(derive.Facts{Unlock: held, LatestRun: run})
	if state != derive.PushPending || !strings.Contains(string(reason), "#259") {
		t.Errorf("Status(facts) = %v, %q, want push pending naming #259", state, reason)
	}

	twoHeld := derive.Unlock{Blocking: []derive.TicketURL{"#259", "#260"}}
	state, reason = derive.Status(derive.Facts{Unlock: twoHeld, LatestRun: run})
	if state != derive.PushPending || !strings.Contains(string(reason), "#259, #260") {
		t.Errorf("Status(facts) = %v, %q, want both blockers named", state, reason)
	}

	untracked := derive.Unlock{Reason: "blocked by #9, which is not a tracked ticket"}
	state, reason = derive.Status(derive.Facts{Unlock: untracked, LatestRun: run})
	if state != derive.PushPending || !strings.Contains(string(reason), "not a tracked ticket") {
		t.Errorf("Status(facts) = %v, %q, want the unlock reason", state, reason)
	}

	free := noBlockers
	state, reason = derive.Status(derive.Facts{Unlock: free, LatestRun: run})
	if state != derive.PushPending || reason != "agent finished with commits, waiting to push" {
		t.Errorf("Status(facts) = %v, %q, want today's push pending reason", state, reason)
	}

	state, _ = derive.Status(derive.Facts{Unlock: free, LatestRun: run, Raise: derive.RaiseManual})
	if state != derive.AwaitingPR {
		t.Errorf("Status(manual, unlocked) = %v, want awaiting PR", state)
	}
	state, _ = derive.Status(derive.Facts{Unlock: untracked, LatestRun: run, Raise: derive.RaiseManual})
	if state != derive.PushPending {
		t.Errorf("Status(manual, locked) = %v, want push pending", state)
	}
}

func statusCancelledWithNoRun(t *testing.T) {
	t.Parallel()

	state, reason := derive.Status(derive.Facts{
		Unlock:          noBlockers,
		Authorised:      true,
		CancelledMember: true,
	})
	if state != derive.Cancelled {
		t.Errorf("Status(facts) state = %v, want cancelled", state)
	}
	if reason == "" {
		t.Error(`Status(facts) reason = "", want one`)
	}
}

func statusNeverCancelledOnceRun(t *testing.T) {
	t.Parallel()

	state, _ := derive.Status(derive.Facts{
		Unlock:          noBlockers,
		LatestRun:       option.Some(derive.RunFact{Alive: true}),
		CancelledMember: true,
	})
	if state != derive.Running {
		t.Errorf("Status(facts) state = %v, want running: a row that ever ran is never cancelled", state)
	}
}

type latestRunCase struct {
	name      string
	latestRun option.Option[derive.RunFact]
	wantState derive.State
	reasonHas []string
}

func statusLatestRunOutcome(t *testing.T) {
	t.Parallel()

	tests := []latestRunCase{
		{
			name:      "an alive run derives running regardless of unlock or authorisation",
			latestRun: option.Some(derive.RunFact{Alive: true}),
			wantState: derive.Running,
		},
		{
			name: "a dead run with no commits derives failed, naming the log path",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeFailed), LogPath: "/state/runs/7.jsonl",
			}),
			wantState: derive.Failed,
			reasonHas: []string{"no commits", "/state/runs/7.jsonl"},
		},
		{
			name: "a dead run with no commits whose issue is closed derives issue closed",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeFailed), LogPath: "/state/runs/7.jsonl", IssueClosed: true,
			}),
			wantState: derive.IssueClosed,
			reasonHas: []string{"no commits", "issue is closed"},
		},
		{
			name: "a failed step whose issue is closed derives issue closed rather than parked",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeFailed), IssueClosed: true,
				Next: option.Some(workflow.Next{Kind: workflow.NextPark, Reason: "step check ended failed"}),
			}),
			wantState: derive.IssueClosed,
		},
		{
			name: "a dead run with commits derives push pending",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), LogPath: "/state/runs/8.jsonl",
			}),
			wantState: derive.PushPending,
		},
		{
			name: "an asked run derives awaiting input with the question's first line",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeAsked),
				Question: "Which database?\nPostgres or SQLite.",
			}),
			wantState: derive.AwaitingInput,
			reasonHas: []string{"Which database?"},
		},
		{
			name: "a JSON question derives awaiting input with its text's first line",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeAsked),
				Question: `{"text":"Which database?\nPostgres or SQLite.","items":[]}`,
			}),
			wantState: derive.AwaitingInput,
			reasonHas: []string{"Which database?"},
		},
		{
			name: "a missing-dependency question derives awaiting input with its own wording",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeAsked),
				Question: derive.MissingDependencyMarker + " the #32 parser is not on this branch",
			}),
			wantState: derive.AwaitingInput,
			reasonHas: []string{"blocker work missing from the branch", "the #32 parser"},
		},
		{
			name: "a continued run derives queued while the resume is pending",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeContinued),
			}),
			wantState: derive.Queued,
			reasonHas: []string{"resuming with your message"},
		},
		{
			name: "a failed cut derives failed",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeCutFailed),
			}),
			wantState: derive.Failed,
			reasonHas: []string{"cutting the worktree failed"},
		},
		{
			name: "a refused push derives push refused, naming every denied path and rule",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PushRefused: true,
				PushDenied: []delivery.PathMatch{{Path: ".env.local", Rule: ".env*"}, {Path: ".npmrc", Rule: ".npmrc"}},
			}),
			wantState: derive.PushRefused,
			reasonHas: []string{"push refused: .env.local (.env*), .npmrc (.npmrc)"},
		},
		{
			name: "a refused push recorded as a bare path derives a reason without a rule",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PushRefused: true,
				PushDenied: []delivery.PathMatch{{Path: ".mergify.yml"}},
			}),
			wantState: derive.PushRefused,
			reasonHas: []string{"push refused: .mergify.yml"},
		},
		{
			name: "a push or PR-create failure derives push failed",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PushFailed: true,
			}),
			wantState: derive.PushFailed,
		},
		{
			name: "commits with no push attempt yet still derives push pending",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush),
			}),
			wantState: derive.PushPending,
		},
	}
	checkLatestRun(t, tests)
}

func statusLatestRunVerdict(t *testing.T) {
	t.Parallel()

	tests := []latestRunCase{
		{
			name: "an open PR with no verdict yet derives checking",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
			}),
			wantState: derive.Checking,
			reasonHas: []string{"no verdict yet"},
		},
		{
			name: "an open PR with a checking verdict derives checking, naming the verdict's reason",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				Verdict: option.Some(verdict.Result{Kind: verdict.Checking, Reason: "check config changed"}),
			}),
			wantState: derive.Checking,
			reasonHas: []string{"check config changed"},
		},
		{
			name: "an open PR with a review-me verdict derives review me",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				Verdict: option.Some(verdict.Result{Kind: verdict.ReviewMe, Reason: "every required check passed"}),
			}),
			wantState: derive.ReviewMe,
			reasonHas: []string{"every required check passed"},
		},
		{
			name: "an open PR with a needs-you verdict derives needs you over push facts alone",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				Verdict: option.Some(verdict.Result{Kind: verdict.NeedsYou, Reason: "a required check failed"}),
			}),
			wantState: derive.NeedsYou,
			reasonHas: []string{"a required check failed"},
		},
		{
			name: "a waiting-on-producer-deploy verdict derives waiting on producer deploy",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				Verdict: option.Some(verdict.Result{
					Kind:   verdict.WaitingOnProducerDeploy,
					Reason: "every required check passed except the compat check",
				}),
			}),
			wantState: derive.WaitingOnProducerDeploy,
			reasonHas: []string{"except the compat check"},
		},
		{
			name: "a base-moved verdict derives base moved even over a needs-you check reading",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				Verdict: option.Some(verdict.Result{
					Kind:   verdict.BaseMoved,
					Reason: "base moved: the parent advanced past what this branch was cut from",
				}),
			}),
			wantState: derive.BaseMoved,
			reasonHas: []string{"the parent advanced"},
		},
		{
			name: "a refused fast-forward derives needs you naming the reason, outranking base moved",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				Verdict: option.Some(verdict.Result{Kind: verdict.BaseMoved}), RefreshRefused: true,
				RefreshRefusedReason: "not a fast-forward: diverged from origin/cc-1",
			}),
			wantState: derive.NeedsYou,
			reasonHas: []string{"not a fast-forward"},
		},
	}
	checkLatestRun(t, tests)
}

func statusLatestRunPrecedence(t *testing.T) {
	t.Parallel()

	tests := []latestRunCase{
		{
			name: "the pull request having merged outranks an open-PR verdict",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: false, PRMerged: true,
				Verdict: option.Some(verdict.Result{Kind: verdict.ReviewMe, Reason: "every required check passed"}),
			}),
			wantState: derive.PRMerged,
		},
		{
			name: "the pull request having closed unmerged outranks a would-be checking state",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PRClosedUnmerged: true,
			}),
			wantState: derive.Withdrawn,
		},
		{
			name: "an unresolved merge derives refresh conflicted over base moved and a refused fast-forward",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				MidMerge: true, Verdict: option.Some(verdict.Result{Kind: verdict.BaseMoved}), RefreshRefused: true,
				RefreshRefusedReason: "not a fast-forward: diverged from origin/cc-1",
			}),
			wantState: derive.RefreshConflicted,
			reasonHas: []string{"mid-merge"},
		},
		{
			name: "an unresolved merge outranks a push failure, whose re-run would spawn into it",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), MidMerge: true, PushFailed: true,
			}),
			wantState: derive.RefreshConflicted,
		},
		{
			name: "a merged pull request outranks an unresolved merge in the worktree",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PRMerged: true, MidMerge: true,
			}),
			wantState: derive.PRMerged,
		},
		{
			name: "a branch that no longer merges into main derives conflicts with main, naming the branch",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				ConflictsWithMain: true, ConflictsWithMainReason: "cc-9-example no longer merges cleanly into main",
			}),
			wantState: derive.ConflictsWithMain,
			reasonHas: []string{"no longer merges cleanly into main"},
		},
		{
			name: "conflicts with main outranks a refused fast-forward and a base-moved verdict",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				ConflictsWithMain: true, ConflictsWithMainReason: "cc-9-example no longer merges cleanly into main",
				Verdict: option.Some(verdict.Result{Kind: verdict.BaseMoved}), RefreshRefused: true,
				RefreshRefusedReason: "not a fast-forward: diverged from origin/cc-1",
			}),
			wantState: derive.ConflictsWithMain,
		},
		{
			name: "an unresolved merge outranks conflicts with main, whose refresh would spawn into it",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), MidMerge: true, ConflictsWithMain: true,
			}),
			wantState: derive.RefreshConflicted,
		},
		{
			name: "a merged pull request outranks a branch that no longer merges into main",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PRMerged: true, ConflictsWithMain: true,
			}),
			wantState: derive.PRMerged,
		},
		{
			name: "a conflicting peer holds the push, naming the peer",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				ConflictingPeer: "cc-9-lower-ref",
			}),
			wantState: derive.PushPending,
			reasonHas: []string{"cc-9-lower-ref"},
		},
		{
			name: "conflicts with main outranks a conflicting peer",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				ConflictsWithMain: true, ConflictsWithMainReason: "cc-9-example no longer merges cleanly into main",
				ConflictingPeer: "cc-9-lower-ref",
			}),
			wantState: derive.ConflictsWithMain,
		},
		{
			name: "a conflicting peer outranks a review-me verdict, which it suppresses",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomePush), PROpen: true,
				ConflictingPeer: "cc-9-lower-ref",
				Verdict:         option.Some(verdict.Result{Kind: verdict.ReviewMe, Reason: "every required check passed"}),
			}),
			wantState: derive.PushPending,
			reasonHas: []string{"cc-9-lower-ref"},
		},
	}
	checkLatestRun(t, tests)
}

func checkLatestRun(t *testing.T, tests []latestRunCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state, reason := derive.Status(derive.Facts{Unlock: noBlockers, Authorised: false, LatestRun: tt.latestRun})
			if state != tt.wantState {
				t.Errorf("Status(facts) state = %v, want %v (reason %q)", state, tt.wantState, reason)
			}
			for _, want := range tt.reasonHas {
				if !strings.Contains(string(reason), want) {
					t.Errorf("Status(facts) reason = %q, want it to contain %q", reason, want)
				}
			}
		})
	}
}

func statusMergedOverALaterRun(t *testing.T) {
	t.Parallel()

	unlocked := noBlockers

	tests := []struct {
		name      string
		latestRun option.Option[derive.RunFact]
	}{
		{
			name: "a later failed run with no push row (#251)",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeFailed), PRMerged: true,
			}),
		},
		{
			name: "a later failed cut (#251)",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeCutFailed), PRMerged: true,
			}),
		},
		{
			name: "a failed run whose branch was pushed and merged outside the daemon (#234)",
			latestRun: option.Some(derive.RunFact{
				Alive: false, Outcome: option.Some(derive.OutcomeFailed), LogPath: "/state/runs/4.jsonl",
				PRMerged: true,
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state, reason := derive.Status(derive.Facts{Unlock: unlocked, Authorised: false, LatestRun: tt.latestRun})
			if state != derive.PRMerged {
				t.Errorf("Status(facts) state = %v, want merged", state)
			}
			if reason != "pull request merged" {
				t.Errorf("Status(facts) reason = %q, want %q", reason, "pull request merged")
			}
		})
	}
}

func statusFailedWithoutAMergedPR(t *testing.T) {
	t.Parallel()

	unlocked := noBlockers
	state, _ := derive.Status(derive.Facts{
		Unlock: unlocked, Authorised: false,
		LatestRun: option.Some(derive.RunFact{Alive: false, Outcome: option.Some(derive.OutcomeFailed)}),
	})
	if state != derive.Failed {
		t.Errorf("Status(facts) state = %v, want failed", state)
	}
}

func statusUndisposedRunNotFailed(t *testing.T) {
	t.Parallel()

	state, _ := derive.Status(derive.Facts{
		Unlock:    noBlockers,
		LatestRun: option.Some(derive.RunFact{Alive: false, Outcome: option.None[derive.Outcome]()}),
	})
	if state == derive.Failed {
		t.Errorf("Status(facts) state = %v, want anything but failed for a run with no outcome", state)
	}
}

func statusNoLatestRun(t *testing.T) {
	t.Parallel()

	state, reason := derive.Status(derive.Facts{
		Unlock:     noBlockers,
		Authorised: false,
	})
	if state != derive.Ready || reason != "no blockers" {
		t.Errorf("Status(facts) = %v, %q, want ready, \"no blockers\"", state, reason)
	}
}

func statusWithdrawnOnceRun(t *testing.T) {
	t.Parallel()

	blockerClosed := derive.Unlock{
		Reason:        "blocked by sandbox://CC-1: cc-1's pull request was closed without merging",
		BlockerClosed: true,
	}

	tests := []struct {
		name      string
		latestRun option.Option[derive.RunFact]
	}{
		{name: "a live run", latestRun: option.Some(derive.RunFact{Alive: true})},
		{name: "a failed run", latestRun: option.Some(derive.RunFact{Outcome: option.Some(derive.OutcomeFailed)})},
		{name: "a run still waiting to push",
			latestRun: option.Some(derive.RunFact{Outcome: option.Some(derive.OutcomePush)})},
		{
			name:      "a run already checking",
			latestRun: option.Some(derive.RunFact{Outcome: option.Some(derive.OutcomePush), PROpen: true}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state, reason := derive.Status(derive.Facts{Unlock: blockerClosed, Authorised: true, LatestRun: tt.latestRun})
			if state != derive.Withdrawn {
				t.Errorf("Status(facts) state = %v, want withdrawn", state)
			}
			if reason != blockerClosed.Reason {
				t.Errorf("Status(facts) reason = %q, want the unlock reason %q", reason, blockerClosed.Reason)
			}
		})
	}
}

func statusNeverWithdrawnWithoutARun(t *testing.T) {
	t.Parallel()

	blockerClosed := derive.Unlock{
		Reason: "blocked by sandbox://CC-1", BlockerClosed: true, Blocking: []derive.TicketURL{"sandbox://CC-1"},
	}

	state,
		_ := derive.Status(derive.Facts{Unlock: blockerClosed, Authorised: false, LatestRun: option.None[derive.RunFact]()})
	if state != derive.Blocked {
		t.Errorf("Status(facts) state = %v, want blocked: no run ever happened", state)
	}

	state,
		_ = derive.Status(derive.Facts{Unlock: blockerClosed, Authorised: true, LatestRun: option.None[derive.RunFact]()})
	if state != derive.Queued {
		t.Errorf("Status(facts) state = %v, want queued: authorised but never launched", state)
	}
}

func statusBlocksOnAConflictedBase(t *testing.T) {
	t.Parallel()

	for _, authorised := range []bool{false, true} {
		state, reason := derive.Status(derive.Facts{
			Unlock:         derive.Unlock{Unlocked: true, BaseBranch: "cc-1-first", Reason: "every blocker has a pull request"},
			Authorised:     authorised,
			ConflictedBase: "cc-1-first",
		})
		if state != derive.Blocked {
			t.Errorf("Status(authorised %t) state = %v, want blocked", authorised, state)
		}
		if !strings.Contains(string(reason), "cc-1-first") {
			t.Errorf("Status(authorised %t) reason = %q, want it to name cc-1-first", authorised, reason)
		}
	}
}

func statusRunOverAConflictedBase(t *testing.T) {
	t.Parallel()

	state, _ := derive.Status(derive.Facts{
		Unlock:         derive.Unlock{Unlocked: true, BaseBranch: "cc-1-first"},
		Authorised:     true,
		ConflictedBase: "cc-1-first",
		LatestRun:      option.Some(derive.RunFact{Alive: true}),
	})
	if state != derive.Running {
		t.Errorf("Status(facts) state = %v, want running", state)
	}
}
