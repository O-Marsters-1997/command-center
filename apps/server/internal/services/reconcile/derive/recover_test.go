package derive_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func TestSnapshot_AutoFollowUps(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1")
	rules := derive.Rules{Checks: map[string]verdict.Predicate{"r": {Success: "CI"}}}
	failed := func(attempt int) derive.CheckState {
		return derive.CheckState{Status: "COMPLETED", Conclusion: "FAILURE", Attempt: attempt}
	}

	tests := []struct {
		name      string
		check     derive.CheckState
		history   derive.AutoHistory
		intents   []derive.Intent
		want      []derive.AutoFollowUp
		wantState derive.State
	}{
		{name: "failed twice", check: failed(2),
			want:      []derive.AutoFollowUp{{Ticket: first.URL, Cause: derive.CauseCIFailed, Tip: "tip"}},
			wantState: derive.CIFailed},
		{name: "second round after the first", check: failed(2), history: derive.AutoHistory{Rounds: 1, LastTip: "old"},
			want:      []derive.AutoFollowUp{{Ticket: first.URL, Cause: derive.CauseCIFailed, Tip: "tip"}},
			wantState: derive.CIFailed},
		{name: "failed once is still a rerun", check: failed(1), wantState: derive.CIFailed},
		{name: "attempt unread", check: failed(0), wantState: derive.CIFailed},
		{name: "round already run for this tip", check: failed(2),
			history: derive.AutoHistory{Rounds: 1, LastTip: "tip"}, wantState: derive.CIFailed},
		{name: "rounds spent park the ticket", check: failed(2),
			history: derive.AutoHistory{Rounds: derive.MaxAutoRounds, LastTip: "old"}, wantState: derive.Parked},
		{name: "operator intent pending", check: failed(2), wantState: derive.CIFailed,
			intents: []derive.Intent{{ID: 1, Ticket: first.URL, Verb: derive.VerbFollowUp}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			obs.PRs[key(first.Branch)] = derive.PR{
				Number: 1, State: derive.Open, HeadOid: "tip", Checks: map[string]derive.CheckState{"CI": tt.check},
			}
			snap := deriveSnap(rules, derive.Input{
				Tickets: []derive.Ticket{first}, Obs: obs,
				Runs:    map[derive.TicketURL]derive.RunSummary{first.URL: {Outcome: option.Some(derive.OutcomePush)}},
				Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{first.URL: {PushedTip: "tip"}}},
				Auto:    map[derive.TicketURL]derive.AutoHistory{first.URL: tt.history},
				Intents: map[derive.TicketURL][]derive.Intent{first.URL: tt.intents},
			})
			if got := entry(t, snap, first.URL).State; got != tt.wantState {
				t.Errorf("state = %s, want %s", got, tt.wantState)
			}
			if diff := cmp.Diff(tt.want, snap.AutoFollowUps(), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("AutoFollowUps() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_AutoRemovals(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1")

	checkedOut := map[derive.BranchRef]string{key(first.Branch): "/wt/cc-1"}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name      string
		pr        derive.PRState
		worktrees map[derive.BranchRef]string
		intents   []derive.Intent
		held      []derive.Intent
		refusals  map[derive.TicketURL]derive.RemovalRefusal
		failed    bool
		want      []derive.TicketURL
	}{
		{name: "no commits and issue closed", worktrees: checkedOut, failed: true, want: []derive.TicketURL{first.URL}},
		{name: "pull request closed", pr: derive.Closed, worktrees: checkedOut, want: []derive.TicketURL{first.URL}},
		{name: "merged with a worktree", pr: derive.Merged, worktrees: checkedOut, want: []derive.TicketURL{first.URL}},
		{name: "open pull request", pr: derive.Open, worktrees: checkedOut},
		{name: "worktree already gone", pr: derive.Merged},
		{name: "intent pending", pr: derive.Merged, worktrees: checkedOut,
			intents: []derive.Intent{{ID: 1, Ticket: first.URL, Verb: derive.VerbRemoveWorktree}}},
		{name: "intent held for undo", pr: derive.Merged, worktrees: checkedOut,
			held: []derive.Intent{{ID: 1, Ticket: first.URL, Verb: derive.VerbRemoveWorktree}}},
		{name: "removal refused just now", pr: derive.Merged, worktrees: checkedOut,
			refusals: map[derive.TicketURL]derive.RemovalRefusal{first.URL: {Detail: "worktree is dirty", At: now}}},
		{name: "removal refused long ago", pr: derive.Merged, worktrees: checkedOut,
			refusals: map[derive.TicketURL]derive.RemovalRefusal{first.URL: {
				Detail: "worktree is dirty", At: now.Add(-derive.RemovalRetryAfter),
			}},
			want: []derive.TicketURL{first.URL}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			obs.PRs[key(first.Branch)] = derive.PR{Number: 1, State: tt.pr}
			obs.Worktrees = tt.worktrees
			outcome := derive.OutcomePush
			if tt.failed {
				outcome = derive.OutcomeFailed
				obs.ClosedIssues[first.URL] = true
			}
			snap := deriveSnap(derive.Rules{}, derive.Input{
				Tickets: []derive.Ticket{first}, Obs: obs, Now: now,
				Runs:     map[derive.TicketURL]derive.RunSummary{first.URL: {Outcome: option.Some(outcome)}},
				Intents:  map[derive.TicketURL][]derive.Intent{first.URL: tt.intents},
				Held:     map[derive.TicketURL][]derive.Intent{first.URL: tt.held},
				Removals: tt.refusals,
			})
			if diff := cmp.Diff(tt.want, snap.AutoRemovals(), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("AutoRemovals() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_Undoable(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1")

	tests := []struct {
		name string
		pr   derive.PRState
		url  derive.TicketURL
		want bool
	}{
		{name: "open pull request", pr: derive.Open, url: first.URL, want: true},
		{name: "merged pull request", pr: derive.Merged, url: first.URL},
		{name: "unknown ticket", pr: derive.Open, url: "sandbox://missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			obs.PRs[key(first.Branch)] = derive.PR{Number: 1, State: tt.pr}
			snap := deriveSnap(derive.Rules{}, derive.Input{
				Tickets: []derive.Ticket{first}, Obs: obs,
				Runs: map[derive.TicketURL]derive.RunSummary{first.URL: {Outcome: option.Some(derive.OutcomePush)}},
			})
			if got := snap.Undoable(tt.url); got != tt.want {
				t.Errorf("Undoable(%q) = %t, want %t", tt.url, got, tt.want)
			}
		})
	}
}

func TestSnapshot_AutoFollowUps_VerifyFailed(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1")
	failedVerify := derive.VerifyFact{Tip: "t1", Outcome: option.Some(derive.OutcomeFailed), LogPath: "verify.log"}
	started := []derive.AutoFollowUp{{Ticket: first.URL, Cause: derive.CauseVerifyFailed, Tip: "t1",
		LogPath: "verify.log"}}

	tests := []struct {
		name      string
		history   derive.AutoHistory
		want      []derive.AutoFollowUp
		wantState derive.State
	}{
		{name: "a failed verify on the tip", want: started, wantState: derive.VerificationFailed},
		{name: "a spent round counts toward the shared cap", history: derive.AutoHistory{Rounds: 1, LastTip: "old"},
			want: started, wantState: derive.VerificationFailed},
		{name: "round already run for this tip", history: derive.AutoHistory{Rounds: 1, LastTip: "t1"},
			wantState: derive.VerificationFailed},
		{name: "rounds spent park the ticket", history: derive.AutoHistory{Rounds: derive.MaxAutoRounds, LastTip: "old"},
			wantState: derive.Parked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			obs.LocalTips[key(first.Branch)] = "t1"
			snap := deriveSnap(derive.Rules{Verify: map[string]bool{"r": true}}, derive.Input{
				Tickets: []derive.Ticket{first}, Obs: obs,
				Runs:     map[derive.TicketURL]derive.RunSummary{first.URL: {Outcome: option.Some(derive.OutcomePush)}},
				Verifies: map[derive.TicketURL]derive.VerifyFact{first.URL: failedVerify},
				Auto:     map[derive.TicketURL]derive.AutoHistory{first.URL: tt.history},
			})
			if got := entry(t, snap, first.URL).State; got != tt.wantState {
				t.Errorf("state = %s, want %s", got, tt.wantState)
			}
			if diff := cmp.Diff(tt.want, snap.AutoFollowUps(), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("AutoFollowUps() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_ParkedLocksItsDependents(t *testing.T) {
	t.Parallel()
	parked, child, grandchild, merged := ticket("1", "cc-1"), ticket("2", "cc-2"), ticket("3", "cc-3"), ticket("4", "cc-4")
	child.BlockedBy = []derive.TicketURL{parked.URL}
	grandchild.BlockedBy = []derive.TicketURL{child.URL}
	merged.BlockedBy = []derive.TicketURL{parked.URL}
	obs := derive.NewObservation(time.Time{})
	obs.PRs[key(parked.Branch)] = derive.PR{
		Number: 1, State: derive.Open, HeadOid: "tip",
		Checks: map[string]derive.CheckState{"CI": {Status: "COMPLETED", Conclusion: "FAILURE", Attempt: 2}},
	}
	obs.PRs[key(merged.Branch)] = derive.PR{Number: 4, State: derive.Merged}
	in := derive.Input{
		Tickets: []derive.Ticket{parked, child, grandchild, merged}, Obs: obs,
		Runs:    map[derive.TicketURL]derive.RunSummary{parked.URL: {Outcome: option.Some(derive.OutcomePush)}},
		Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{parked.URL: {PushedTip: "tip"}}},
		Auto:    map[derive.TicketURL]derive.AutoHistory{parked.URL: {Rounds: derive.MaxAutoRounds, LastTip: "old"}},
	}
	rules := derive.Rules{Checks: map[string]verdict.Predicate{"r": {Success: "CI"}}}

	snap := deriveSnap(rules, in)
	if got := entry(t, snap, parked.URL); got.State != derive.Parked || got.LockedBehind != 2 {
		t.Errorf("parked entry = state %s, locked %d, want parked, 2", got.State, got.LockedBehind)
	}
	var parkedTransitions int
	for _, tr := range snap.Transitions() {
		if tr.Kind == derive.TransitionParked {
			parkedTransitions++
		}
	}
	if parkedTransitions != 1 {
		t.Errorf("parked transitions = %d, want 1", parkedTransitions)
	}

	in.Recorded = map[derive.TicketURL]derive.Recorded{parked.URL: {Parked: true}}
	for _, tr := range deriveSnap(rules, in).Transitions() {
		if tr.Kind == derive.TransitionParked {
			t.Errorf("recorded park produced %v, want none", tr)
		}
	}
}

func TestSnapshot_Reruns(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1")
	const lintURL = "https://github.com/o/r/actions/runs/1/job/2"
	const buildURL = "https://github.com/o/r/actions/runs/3/job/4"
	failed := func(url string, attempt int) derive.CheckState {
		return derive.CheckState{Status: "COMPLETED", Conclusion: "FAILURE", DetailsURL: url, Attempt: attempt}
	}

	tests := []struct {
		name  string
		state derive.PRState
		check map[string]derive.CheckState
		want  []derive.Rerun
	}{
		{name: "failed on attempt 1", state: derive.Open,
			check: map[string]derive.CheckState{"Lint": failed(lintURL, 1)},
			want:  []derive.Rerun{{Ticket: first.URL, DetailsURL: lintURL}}},
		{name: "failed checks list in name order", state: derive.Open,
			check: map[string]derive.CheckState{"Lint": failed(lintURL, 1), "Build": failed(buildURL, 1)},
			want: []derive.Rerun{
				{Ticket: first.URL, DetailsURL: buildURL}, {Ticket: first.URL, DetailsURL: lintURL},
			}},
		{name: "failed on attempt 2 is never rerun", state: derive.Open,
			check: map[string]derive.CheckState{"Lint": failed(lintURL, 2)}},
		{name: "attempt unread", state: derive.Open,
			check: map[string]derive.CheckState{"Lint": failed(lintURL, 0)}},
		{name: "passed on attempt 1", state: derive.Open,
			check: map[string]derive.CheckState{
				"Lint": {Status: "COMPLETED", Conclusion: "SUCCESS", DetailsURL: lintURL, Attempt: 1},
			}},
		{name: "still running", state: derive.Open,
			check: map[string]derive.CheckState{"Lint": {Status: "IN_PROGRESS", DetailsURL: lintURL, Attempt: 1}}},
		{name: "merged PR", state: derive.Merged,
			check: map[string]derive.CheckState{"Lint": failed(lintURL, 1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			obs.PRs[key(first.Branch)] = derive.PR{Number: 1, State: tt.state, Checks: tt.check}
			snap := deriveSnap(derive.Rules{}, derive.Input{Tickets: []derive.Ticket{first}, Obs: obs})
			if diff := cmp.Diff(tt.want, snap.Reruns(), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Reruns() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
