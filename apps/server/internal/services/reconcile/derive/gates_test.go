package derive_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestSnapshot_Intents(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1-first")
	second := ticket("2", "cc-2-second")
	snap := deriveSnap(derive.Rules{}, derive.Input{
		Tickets: []derive.Ticket{first, second},
		Intents: map[derive.TicketURL][]derive.Intent{
			first.URL: {
				{ID: 3, Ticket: first.URL, Verb: derive.VerbReRun},
				{ID: 1, Ticket: first.URL, Verb: derive.VerbKill},
			},
			second.URL: {
				{ID: 2, Ticket: second.URL, Verb: derive.VerbReRun, Payload: "again"},
			},
		},
	})

	want := []derive.Intent{
		{ID: 2, Ticket: second.URL, Verb: derive.VerbReRun, Payload: "again"},
		{ID: 3, Ticket: first.URL, Verb: derive.VerbReRun},
	}
	if diff := cmp.Diff(want, snap.Intents(derive.VerbReRun)); diff != "" {
		t.Errorf("Intents(re-run) mismatch (-want +got):\n%s", diff)
	}
	if got := snap.Intents(derive.VerbAbort); len(got) != 0 {
		t.Errorf("Intents(abort) = %v, want none", got)
	}
}

func TestSnapshot_Removal(t *testing.T) {
	t.Parallel()
	blocker := ticket("1", "cc-1-blocker")
	child := ticket("2", "cc-2-child", blocker.URL)
	pushed := derive.PushRow{PushedTip: "pushed"}
	ran := map[derive.TicketURL]derive.RunSummary{child.URL: {Outcome: option.Some(derive.OutcomePush)}}

	tests := []struct {
		name string
		in   derive.Input
		want derive.Removal
	}{
		{
			name: "merged pull request proves its head and the last push",
			in: derive.Input{
				Obs: derive.Observation{PRs: map[derive.BranchRef]derive.PR{
					key(child.Branch): {State: derive.Merged, HeadOid: "head"},
				}},
				Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{child.URL: pushed}},
			},
			want: derive.Removal{ProvenTips: []derive.SHA{"pushed", "head"}},
		},
		{
			name: "closed blocker with a run is removable on the last push alone",
			in: derive.Input{
				Obs: derive.Observation{PRs: map[derive.BranchRef]derive.PR{
					key(blocker.Branch): {State: derive.Closed},
				}},
				Runs:    ran,
				Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{child.URL: pushed}},
			},
			want: derive.Removal{ProvenTips: []derive.SHA{"pushed"}},
		},
		{
			name: "own pull request closed unmerged is removable",
			in: derive.Input{
				Obs:  derive.Observation{PRs: map[derive.BranchRef]derive.PR{key(child.Branch): {State: derive.Closed}}},
				Runs: ran,
			},
			want: derive.Removal{},
		},
		{
			name: "failed run with no commits and a closed issue is removable",
			in: derive.Input{
				Obs: derive.Observation{
					PRs:          openPRs(blocker, child),
					ClosedIssues: map[derive.TicketURL]bool{child.URL: true},
				},
				Runs: map[derive.TicketURL]derive.RunSummary{child.URL: {Outcome: option.Some(derive.OutcomeFailed)}},
			},
			want: derive.Removal{},
		},
		{
			name: "neither merged nor withdrawn",
			in:   derive.Input{Obs: derive.Observation{PRs: openPRs(blocker, child)}, Runs: ran},
			want: derive.Removal{Refusal: "neither merged nor withdrawn"},
		},
		{
			name: "agent awaiting an answer holds its worktree even when merged",
			in: derive.Input{
				Obs: derive.Observation{PRs: map[derive.BranchRef]derive.PR{key(child.Branch): {State: derive.Merged}}},
				Runs: map[derive.TicketURL]derive.RunSummary{
					child.URL: {Outcome: option.Some(derive.OutcomeAsked)},
				},
			},
			want: derive.Removal{Refusal: derive.HeldWorktreeRefusal},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.in.Tickets = []derive.Ticket{blocker, child}
			got := deriveSnap(derive.Rules{}, tt.in).Removal(child.URL)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Removal(%s) mismatch (-want +got):\n%s", child.URL, diff)
			}
		})
	}
}

func TestSnapshot_Retargets(t *testing.T) {
	t.Parallel()
	base := ticket("1", "cc-1-base")
	child := ticket("2", "cc-2-child", base.URL)
	row := derive.PushRow{PushedTip: "tip", BaseBranch: base.Branch, BaseSHAAtPush: "b0"}
	tests := []struct {
		name string
		prs  map[derive.BranchRef]derive.PR
		row  derive.PushRow
		want []derive.Retarget
	}{
		{name: "base merged, child open", prs: map[derive.BranchRef]derive.PR{
			key(base.Branch): {State: derive.Merged}, key(child.Branch): {State: derive.Open},
		}, row: row, want: []derive.Retarget{{Ticket: child.URL, Row: row}}},
		{name: "base still open", prs: openPRs(base, child), row: row},
		{name: "child closed", prs: map[derive.BranchRef]derive.PR{
			key(base.Branch): {State: derive.Merged}, key(child.Branch): {State: derive.Closed},
		}, row: row},
		{name: "already pointed at main", prs: map[derive.BranchRef]derive.PR{
			key(base.Branch): {State: derive.Merged}, key(child.Branch): {State: derive.Open},
		}, row: derive.PushRow{PushedTip: "tip", BaseBranch: derive.DefaultBaseBranch}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			snap := deriveSnap(derive.Rules{}, derive.Input{
				Tickets: []derive.Ticket{base, child},
				Obs:     derive.Observation{PRs: tt.prs},
				Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{child.URL: tt.row}},
			})
			if diff := cmp.Diff(tt.want, snap.Retargets()); diff != "" {
				t.Errorf("Retargets() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_Session(t *testing.T) {
	t.Parallel()
	first := ticket("1", "cc-1-first")
	second := ticket("2", "cc-2-second")
	v1 := workflow.Workflow{Ref: workflow.Ref{Name: "v1", Revision: 1}, Hash: "h1", Steps: []workflow.Step{
		{Name: "implement", Tools: []string{"Edit"}, Resumes: true}, {Name: "pr", Tools: []string{"Read"}},
	}}
	snap := deriveSnap(derive.Rules{}, derive.Input{
		Tickets:   []derive.Ticket{first, second},
		Workflows: map[workflow.Ref]workflow.Workflow{v1.Ref: v1},
		Runs:      map[derive.TicketURL]derive.RunSummary{first.URL: {Workflow: v1.Ref}},
		Passes: map[derive.TicketURL][]workflow.StepRun{first.URL: {
			{ID: 1, Step: "implement", Session: "abc"}, {ID: 2, Step: "pr", Session: "pr-session"},
		}},
	})

	if got, ok := snap.Session(first.URL); !ok || got != "abc" {
		t.Errorf("Session(%s) = %q, %t, want abc, true", first.URL, got, ok)
	}
	if got, ok := snap.Session(second.URL); ok {
		t.Errorf("Session(%s) = %q, true, want none", second.URL, got)
	}

	t.Run("a v0 ticket resumes its single implement session", func(t *testing.T) {
		t.Parallel()
		v0 := workflow.Workflow{
			Ref:   workflow.Ref{Name: "v0", Revision: 1},
			Hash:  "h0",
			Steps: []workflow.Step{{Name: "implement", Resumes: true}},
		}
		snap := deriveSnap(derive.Rules{}, derive.Input{
			Tickets:   []derive.Ticket{first},
			Workflows: map[workflow.Ref]workflow.Workflow{v0.Ref: v0},
			Runs:      map[derive.TicketURL]derive.RunSummary{first.URL: {Workflow: v0.Ref}},
			Passes: map[derive.TicketURL][]workflow.StepRun{first.URL: {
				{ID: 1, Step: "implement", Session: "v0-session"},
			}},
		})
		if got, ok := snap.Session(first.URL); !ok || got != "v0-session" {
			t.Errorf("Session(%s) = %q, %t, want v0-session, true", first.URL, got, ok)
		}
	})
}

func TestSnapshot_Pushable(t *testing.T) {
	t.Parallel()
	tk := ticket("1", "cc-1-first")
	pushed := derive.Push{Ticket: tk.URL, LocalTip: "def"}
	forced := derive.Push{Ticket: tk.URL, LocalTip: "def", Force: true}
	lastPush := func(tip derive.SHA) derive.VerdictFacts {
		return derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{tk.URL: {PushedTip: tip}}}
	}
	run := func(outcome derive.Outcome) map[derive.TicketURL]derive.RunSummary {
		return map[derive.TicketURL]derive.RunSummary{tk.URL: {Outcome: option.Some(outcome)}}
	}

	manual := derive.Rules{Raise: map[string]derive.RaiseMode{tk.Repo: derive.RaiseManual}}
	verify := derive.Rules{Verify: map[string]bool{tk.Repo: true}}

	tests := []struct {
		name  string
		rules derive.Rules
		in    derive.Input
		alive bool
		noTip bool
		want  []derive.Push
	}{
		{name: "never pushed", in: derive.Input{Runs: run(derive.OutcomePush)}, want: []derive.Push{pushed}},
		{name: "manual repo, never pushed", rules: manual, in: derive.Input{Runs: run(derive.OutcomePush)}},
		{
			name:  "manual repo, tip moved past last push",
			rules: manual,
			in:    derive.Input{Runs: run(derive.OutcomePush), Verdict: lastPush("abc")},
			want:  []derive.Push{pushed},
		},
		{name: "outcome is not push", in: derive.Input{Runs: run(derive.OutcomeAsked)}},
		{name: "no run", in: derive.Input{}},
		{name: "agent alive", in: derive.Input{Runs: run(derive.OutcomePush)}, alive: true},
		{name: "no local tip", in: derive.Input{Runs: run(derive.OutcomePush)}, noTip: true},
		{
			name: "push failed",
			in: derive.Input{
				Runs: run(derive.OutcomePush), Pushes: map[derive.TicketURL]derive.PushFact{tk.URL: {Failed: true}},
			},
		},
		{
			name: "push refused",
			in: derive.Input{
				Runs: run(derive.OutcomePush), Pushes: map[derive.TicketURL]derive.PushFact{tk.URL: {Refused: true}},
			},
		},
		{
			name:  "verify pending after a refresh",
			rules: verify,
			in: derive.Input{
				Runs:      run(derive.OutcomePush),
				Refreshes: map[derive.TicketURL]derive.RefreshFact{tk.URL: {Advanced: true}},
			},
		},
		{
			name:  "verify alive",
			rules: verify,
			in: derive.Input{
				Runs:     run(derive.OutcomePush),
				Verifies: map[derive.TicketURL]derive.VerifyFact{tk.URL: {Tip: "def", Alive: true}},
			},
		},
		{
			name:  "verify failed for the tip",
			rules: verify,
			in: derive.Input{
				Runs: run(derive.OutcomePush),
				Verifies: map[derive.TicketURL]derive.VerifyFact{
					tk.URL: {Tip: "def", Outcome: option.Some(derive.OutcomeFailed)},
				},
			},
		},
		{
			name:  "verify passed for the tip",
			rules: verify,
			in: derive.Input{
				Runs:      run(derive.OutcomePush),
				Refreshes: map[derive.TicketURL]derive.RefreshFact{tk.URL: {Advanced: true}},
				Verifies: map[derive.TicketURL]derive.VerifyFact{
					tk.URL: {Tip: "def", Outcome: option.Some(derive.OutcomePassed)},
				},
			},
			want: []derive.Push{pushed},
		},
		{
			name:  "verify failed for an older tip",
			rules: verify,
			in: derive.Input{
				Runs: run(derive.OutcomePush),
				Verifies: map[derive.TicketURL]derive.VerifyFact{
					tk.URL: {Tip: "old", Outcome: option.Some(derive.OutcomeFailed)},
				},
			},
			want: []derive.Push{pushed},
		},
		{name: "tip unchanged since last push", in: derive.Input{Runs: run(derive.OutcomePush), Verdict: lastPush("def")}},
		{
			name: "tip moved past last push",
			in:   derive.Input{Runs: run(derive.OutcomePush), Verdict: lastPush("abc")},
			want: []derive.Push{pushed},
		},
		{
			name: "restack forces",
			in: derive.Input{
				Runs: run(derive.OutcomePush), Verdict: lastPush("abc"),
				Restacked: map[derive.TicketURL]bool{tk.URL: true},
			},
			want: []derive.Push{forced},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			obs := derive.NewObservation(time.Time{})
			if !tt.noTip {
				obs.LocalTips[key(tk.Branch)] = "def"
			}
			obs.Runs[tk.URL] = derive.RunObservation{Alive: tt.alive}
			tt.in.Tickets = []derive.Ticket{tk}
			tt.in.Obs = obs
			got := deriveSnap(tt.rules, tt.in).Pushable(obs)
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Pushable() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_Pushable_Body(t *testing.T) {
	t.Parallel()
	root := ticket("1", "cc-1-first")
	child := ticket("2", "cc-2-second", root.URL)
	o := derive.NewObservation(time.Time{})
	o.LocalTips[key(child.Branch)] = "def"
	o.PRs[key(root.Branch)] = derive.PR{Number: 7, State: derive.Open}
	in := derive.Input{
		Tickets: []derive.Ticket{root, child}, Obs: o,
		Runs: map[derive.TicketURL]derive.RunSummary{child.URL: {Outcome: option.Some(derive.OutcomePush)}},
	}
	rules := derive.Rules{Stacking: map[string]bool{"r": true}}
	got := deriveSnap(rules, in).Pushable(o)
	want := []derive.Push{{Ticket: child.URL, LocalTip: "def", Body: "Merge after #7"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Pushable() mismatch (-want +got):\n%s", diff)
	}
}

func TestSnapshot_Refreshes(t *testing.T) {
	t.Parallel()
	base := ticket("1", "cc-1-base")
	child := ticket("2", "cc-2-child", base.URL)
	row := derive.PushRow{PushedTip: "tip", BaseBranch: base.Branch, BaseSHAAtPush: "b0"}
	conflictAt := func(branchTip, baseTip derive.SHA) derive.RefreshFact {
		return derive.RefreshFact{Tried: true,
			Conflict: option.Some(derive.ConflictAt{BranchTip: branchTip, BaseTip: baseTip})}
	}
	heldAt := func(branchTip, baseTip derive.SHA) derive.RefreshFact {
		return derive.RefreshFact{Held: option.Some(derive.ConflictAt{BranchTip: branchTip, BaseTip: baseTip})}
	}
	tests := []struct {
		name     string
		baseTip  derive.SHA
		childTip derive.SHA
		fact     derive.RefreshFact
		intents  []derive.Intent
		want     []derive.Refresh
	}{
		{name: "base moved", baseTip: "b1", want: []derive.Refresh{{Ticket: child.URL, Row: row}}},
		{name: "base unmoved", baseTip: "b0"},
		{name: "tried and refused", baseTip: "b1", fact: derive.RefreshFact{Tried: true, Refused: true}},
		{name: "conflict at the same tips", baseTip: "b1", childTip: "c1", fact: conflictAt("c1", "b1")},
		{
			name: "conflict superseded by a new base tip", baseTip: "b2", childTip: "c1", fact: conflictAt("c1", "b1"),
			want: []derive.Refresh{{Ticket: child.URL, Row: row}},
		},
		{
			name: "conflict superseded by a new branch tip", baseTip: "b1", childTip: "c2", fact: conflictAt("c1", "b1"),
			want: []derive.Refresh{{Ticket: child.URL, Row: row}},
		},
		{name: "held at the same tips", baseTip: "b1", childTip: "c1", fact: heldAt("c1", "b1")},
		{
			name: "held then the base moves", baseTip: "b2", childTip: "c1", fact: heldAt("c1", "b1"),
			want: []derive.Refresh{{Ticket: child.URL, Row: row}},
		},
		{
			name: "held then the branch moves", baseTip: "b1", childTip: "c2", fact: heldAt("c1", "b1"),
			want: []derive.Refresh{{Ticket: child.URL, Row: row}},
		},
		{
			name: "held but a human asks", baseTip: "b1", childTip: "c1", fact: heldAt("c1", "b1"),
			intents: []derive.Intent{{ID: 1, Ticket: child.URL, Verb: derive.VerbRefresh}},
			want:    []derive.Refresh{{Ticket: child.URL, Row: row, Requested: true}},
		},
		{
			name: "requested once even when the base is unmoved", baseTip: "b0",
			intents: []derive.Intent{
				{ID: 1, Ticket: child.URL, Verb: derive.VerbRefresh},
				{ID: 2, Ticket: child.URL, Verb: derive.VerbRefresh},
			},
			want: []derive.Refresh{{Ticket: child.URL, Row: row, Requested: true}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := derive.Input{
				Tickets: []derive.Ticket{base, child},
				Runs:    map[derive.TicketURL]derive.RunSummary{child.URL: pushedRun()},
				Obs: derive.Observation{
					PRs:        openPRs(base, child),
					BranchTips: map[derive.BranchRef]derive.SHA{key(base.Branch): tt.baseTip, key(child.Branch): tt.childTip},
				},
				Verdict:   derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{child.URL: row}},
				Refreshes: map[derive.TicketURL]derive.RefreshFact{child.URL: tt.fact},
				Intents:   map[derive.TicketURL][]derive.Intent{child.URL: tt.intents},
			}
			snap := deriveSnap(derive.Rules{}, in)
			if diff := cmp.Diff(tt.want, snap.Refreshes()); diff != "" {
				t.Errorf("Refreshes() mismatch (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("never pushed", func(t *testing.T) {
		t.Parallel()
		snap := deriveSnap(derive.Rules{}, derive.Input{
			Tickets: []derive.Ticket{base, child},
			Runs:    map[derive.TicketURL]derive.RunSummary{child.URL: pushedRun()},
			Obs: derive.Observation{
				PRs:        openPRs(base, child),
				BranchTips: map[derive.BranchRef]derive.SHA{key(base.Branch): "b1"},
			},
		})
		if got := snap.Refreshes(); len(got) != 0 {
			t.Errorf("Refreshes() = %v, want none", got)
		}
	})
}

func TestSnapshot_RepoGates(t *testing.T) {
	t.Parallel()
	snap := deriveSnap(derive.Rules{}, derive.Input{
		Repos: []derive.RepoStatus{
			{Name: "ready", Phase: derive.RepoReady},
			{Name: "cloning", Phase: derive.RepoCloning},
			{Name: "merge", Phase: derive.RepoRefused, RefusalKind: derive.RefusalMergeSettings, Refusal: "no merge commits"},
			{Name: "parse", Phase: derive.RepoRefused, RefusalKind: derive.RefusalSettingsParse, Refusal: "bad toml"},
		},
		Obs: derive.Observation{
			SettingsErrors: map[string]string{"parse": "bad toml"},
			RepoErrors:     map[string]string{"errored": "fetch failed"},
		},
	})

	wantSkipped := map[string]bool{"cloning": true, "merge": true, "parse": true, "errored": true}
	if diff := cmp.Diff(wantSkipped, snap.SkippedRepos()); diff != "" {
		t.Errorf("SkippedRepos() mismatch (-want +got):\n%s", diff)
	}
	wantProblems := []string{
		"merge refused (" + string(derive.RefusalMergeSettings) + "): no merge commits",
		"observe errored: fetch failed",
		"settings for parse: bad toml",
	}
	if diff := cmp.Diff(wantProblems, snap.RepoProblems()); diff != "" {
		t.Errorf("RepoProblems() mismatch (-want +got):\n%s", diff)
	}
}
