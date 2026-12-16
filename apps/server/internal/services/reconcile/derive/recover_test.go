package derive_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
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

	fix := workflow.Workflow{
		Ref: workflow.Ref{Name: "v1", Revision: 1}, Hash: "h", MaxFixRounds: 2,
		Steps:     []workflow.Step{{Name: "implement"}, {Name: "fix"}},
		OnFailure: option.Some(workflow.StepName("fix")),
	}
	fedRounds := func(n int) []workflow.StepRun {
		var runs []workflow.StepRun
		for i := range n {
			runs = append(runs, workflow.StepRun{
				Step: "fix", Input: workflow.InputCILog, InputKey: fmt.Sprintf("old-%d", i),
			})
		}
		return runs
	}

	tests := []struct {
		name       string
		check      derive.CheckState
		fedTip     derive.SHA
		passes     []workflow.StepRun
		intents    []derive.Intent
		want       []derive.AutoFollowUp
		wantState  derive.State
		wantReason derive.Reason
	}{
		{name: "failed twice", check: failed(2),
			want:      []derive.AutoFollowUp{{Ticket: first.URL, Tip: "tip"}},
			wantState: derive.CIFailed},
		{name: "second round after the first", check: failed(2), passes: fedRounds(1),
			want:      []derive.AutoFollowUp{{Ticket: first.URL, Tip: "tip"}},
			wantState: derive.CIFailed},
		{name: "failed once", check: failed(1),
			want:      []derive.AutoFollowUp{{Ticket: first.URL, Tip: "tip"}},
			wantState: derive.CIFailed},
		{name: "round already run for this tip", check: failed(2), fedTip: "tip", wantState: derive.CIFailed},
		{name: "rounds spent park the ticket with the factory's reason", check: failed(2), passes: fedRounds(2),
			wantState: derive.Parked, wantReason: "CI still failing after 2 fix rounds"},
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
				Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: {LaunchID: 1, Workflow: fix.Ref}},
				Runs: map[derive.TicketURL]derive.RunSummary{
					first.URL: {Outcome: option.Some(derive.OutcomePush), Workflow: fix.Ref},
				},
				Verdict:   derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{first.URL: {PushedTip: "tip"}}},
				Passes:    map[derive.TicketURL][]workflow.StepRun{first.URL: tt.passes},
				Workflows: map[workflow.Ref]workflow.Workflow{fix.Ref: fix},
				FedTips:   map[derive.TicketURL]derive.SHA{first.URL: tt.fedTip},
				Intents:   map[derive.TicketURL][]derive.Intent{first.URL: tt.intents},
			})
			got := entry(t, snap, first.URL)
			if got.State != tt.wantState {
				t.Errorf("state = %s, want %s", got.State, tt.wantState)
			}
			if tt.wantReason != "" && got.Reason != tt.wantReason {
				t.Errorf("reason = %q, want %q", got.Reason, tt.wantReason)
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
				Detail: "worktree is dirty", At: now.Add(-24 * time.Hour),
			}}},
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
	spent := workflow.Workflow{
		Ref: workflow.Ref{Name: "v1", Revision: 1}, Hash: "h", MaxFixRounds: 1,
		Steps:     []workflow.Step{{Name: "implement"}, {Name: "fix"}},
		OnFailure: option.Some(workflow.StepName("fix")),
	}
	in := derive.Input{
		Tickets: []derive.Ticket{parked, child, grandchild, merged}, Obs: obs,
		Runs:        map[derive.TicketURL]derive.RunSummary{parked.URL: {Outcome: option.Some(derive.OutcomePush)}},
		Verdict:     derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{parked.URL: {PushedTip: "tip"}}},
		Memberships: map[derive.TicketURL]derive.LaunchTicket{parked.URL: {LaunchID: 1, Workflow: spent.Ref}},
		Passes: map[derive.TicketURL][]workflow.StepRun{parked.URL: {
			{Step: "fix", Input: workflow.InputCILog, InputKey: "old"},
		}},
		Workflows: map[workflow.Ref]workflow.Workflow{spent.Ref: spent},
	}
	in.Runs[parked.URL] = derive.RunSummary{Outcome: option.Some(derive.OutcomePush), Workflow: spent.Ref}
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
