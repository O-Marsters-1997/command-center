package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestCurrentWave(t *testing.T) {
	t.Parallel()

	a := ticket("1", "cc-1-a")
	b := ticket("2", "cc-2-b", a.URL)
	for _, tk := range []*derive.Ticket{&a, &b} {
		tk.Feature = "f"
	}
	tests := []struct {
		name   string
		merged []derive.Ticket
		wantN  int
	}{
		{name: "nothing merged", wantN: 1},
		{name: "first wave merged", merged: []derive.Ticket{a}, wantN: 2},
		{name: "all merged", merged: []derive.Ticket{a, b}, wantN: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			prs := openPRs(a, b)
			runs := map[derive.TicketURL]derive.RunSummary{}
			for _, m := range tt.merged {
				prs[key(m.Branch)] = derive.PR{Number: 1, State: derive.Merged}
				runs[m.URL] = derive.RunSummary{}
			}
			snap := deriveSnap(derive.Rules{}, derive.Input{
				Tickets: []derive.Ticket{a, b}, Runs: runs, Obs: derive.Observation{PRs: prs},
			})
			n, of := derive.CurrentWave("f", snap)
			if n != tt.wantN || of != 2 {
				t.Errorf("CurrentWave = %d of %d, want %d of 2", n, of, tt.wantN)
			}
		})
	}
}

func TestWaves(t *testing.T) {
	t.Parallel()

	a := ticket("1", "cc-1-a")
	b := ticket("2", "cc-2-b", a.URL)
	c := ticket("3", "cc-3-c", a.URL, b.URL)
	other := ticket("4", "cc-4-other")
	for _, tk := range []*derive.Ticket{&a, &b, &c} {
		tk.Feature = "f"
	}
	other.Feature = "g"

	tests := []struct {
		name    string
		merged  []derive.Ticket
		feature string
		want    []derive.Wave
	}{
		{
			name:    "unmerged blockers gate the next wave",
			feature: "f",
			want: []derive.Wave{
				{N: 1, Tickets: []derive.TicketURL{a.URL}},
				{N: 2, Tickets: []derive.TicketURL{b.URL}, Waits: []derive.TicketURL{a.URL}},
				{N: 3, Tickets: []derive.TicketURL{c.URL}, Waits: []derive.TicketURL{a.URL, b.URL}},
			},
		},
		{
			name:    "a merged blocker drops out of the waits",
			feature: "f",
			merged:  []derive.Ticket{a},
			want: []derive.Wave{
				{N: 1, Tickets: []derive.TicketURL{a.URL}},
				{N: 2, Tickets: []derive.TicketURL{b.URL}},
				{N: 3, Tickets: []derive.TicketURL{c.URL}, Waits: []derive.TicketURL{b.URL}},
			},
		},
		{name: "an unknown feature has no waves", feature: "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			prs := openPRs(a, b, c)
			runs := map[derive.TicketURL]derive.RunSummary{}
			for _, m := range tt.merged {
				prs[key(m.Branch)] = derive.PR{Number: 1, State: derive.Merged}
				runs[m.URL] = derive.RunSummary{}
			}
			snap := deriveSnap(derive.Rules{}, derive.Input{
				Tickets: []derive.Ticket{a, b, c, other}, Runs: runs, Obs: derive.Observation{PRs: prs},
			})
			got := derive.Waves(tt.feature, snap)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Waves(%q) mismatch (-want +got):\n%s", tt.feature, diff)
			}
			blockers := map[derive.TicketURL][]derive.TicketURL{a.URL: nil, b.URL: {a.URL}, c.URL: {a.URL, b.URL}}
			numbers := derive.WaveNumbers(blockers)
			for _, w := range got {
				for _, url := range w.Tickets {
					if numbers[url] != w.N {
						t.Errorf("%s in wave %d, WaveNumbers says %d", url, w.N, numbers[url])
					}
				}
			}
		})
	}
}

func runStep(command bool) workflow.Next {
	step := workflow.Step{Name: "s"}
	if command {
		step.Command = workflow.CommandVerify
	}
	return workflow.Next{Kind: workflow.NextRun, Step: option.Some(step)}
}

func TestLaunchPlan(t *testing.T) {
	t.Parallel()

	unlocked := noBlockers
	blocked := derive.Unlock{Reason: "blocked"}

	tests := []struct {
		name             string
		candidates       []derive.LaunchCandidate
		currentlyRunning int
		runningCommands  int
		maxAgents        int
		maxCommands      int
		spendPaused      bool
		want             []derive.TicketURL
	}{
		{
			name: "an unlocked authorised hash-matching candidate with no prior run launches",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
			},
			maxAgents: 1,
			want:      []derive.TicketURL{"sandbox://CC-1"},
		},
		{
			name: "eligible candidates launch in input order",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
			},
			maxAgents: 2,
			want:      []derive.TicketURL{"sandbox://CC-2", "sandbox://CC-1"},
		},
		{
			name: "in-flight tickets fill first, then fresh tickets by launch id",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-3", Unlock: unlocked, Authorised: true, PromptHashMatches: true, LaunchID: 9},
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true, LaunchID: 2},
				{URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true, PromptHashMatches: true, InFlight: true, LaunchID: 5},
			},
			maxAgents: 2,
			want:      []derive.TicketURL{"sandbox://CC-2", "sandbox://CC-1"},
		},
		{
			name: "a locked candidate is excluded",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: blocked, Authorised: true, PromptHashMatches: true},
			},
			maxAgents: 1,
			want:      nil,
		},
		{
			name: "an unauthorised candidate is excluded",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: false, PromptHashMatches: true},
			},
			maxAgents: 1,
			want:      nil,
		},
		{
			name: "a mismatched prompt hash is excluded",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: false},
			},
			maxAgents: 1,
			want:      nil,
		},
		{
			name: "a candidate with a prior run is excluded: LaunchPlan never re-runs",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true, HasRun: true},
			},
			maxAgents: 1,
			want:      nil,
		},
		{
			name: "eligible candidates are capped at maxAgents minus currentlyRunning, in input order",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
				{URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
				{URL: "sandbox://CC-3", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
			},
			currentlyRunning: 1,
			maxAgents:        2,
			want:             []derive.TicketURL{"sandbox://CC-1"},
		},
		{
			name: "a candidate with no run whose blocker's CI is red is excluded",
			candidates: []derive.LaunchCandidate{
				{
					URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true,
					PromptHashMatches: true, RedBlocker: "sandbox://CC-1",
				},
			},
			maxAgents: 1,
			want:      nil,
		},
		{
			name: "a candidate whose base already carries a conflict is excluded",
			candidates: []derive.LaunchCandidate{
				{
					URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true,
					PromptHashMatches: true, ConflictedBase: "cc-1-first",
				},
			},
			maxAgents: 1,
			want:      nil,
		},
		{
			name: "in-flight passes take slots before new launches",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
				{URL: "sandbox://CC-2", HasRun: true, InFlight: true},
			},
			maxAgents: 1,
			want:      []derive.TicketURL{"sandbox://CC-2"},
		},
		{
			name: "one agent and one command step launch together under max_agents 1 and max_verifies 1",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(false)},
				{URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(true)},
			},
			maxAgents:   1,
			maxCommands: 1,
			want:        []derive.TicketURL{"sandbox://CC-1", "sandbox://CC-2"},
		},
		{
			name: "a command step over its cap stays queued while an agent slot is free",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(true)},
				{URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(false)},
			},
			runningCommands: 1,
			maxAgents:       1,
			maxCommands:     1,
			want:            []derive.TicketURL{"sandbox://CC-2"},
		},
		{
			name: "a queued command step launches once a command slot frees",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(true)},
			},
			maxCommands: 1,
			want:        []derive.TicketURL{"sandbox://CC-1"},
		},
		{
			name: "command steps are capped at max_verifies in input order",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(true)},
				{URL: "sandbox://CC-2", Unlock: unlocked, Authorised: true, PromptHashMatches: true, Next: runStep(true)},
			},
			maxCommands: 1,
			want:        []derive.TicketURL{"sandbox://CC-1"},
		},
		{
			name: "no free slots launches nothing",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
			},
			currentlyRunning: 1,
			maxAgents:        1,
			want:             nil,
		},
		{
			name: "spend paused excludes an otherwise-eligible candidate",
			candidates: []derive.LaunchCandidate{
				{URL: "sandbox://CC-1", Unlock: unlocked, Authorised: true, PromptHashMatches: true},
			},
			maxAgents:   1,
			spendPaused: true,
			want:        nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			load := derive.Load{Agents: tt.currentlyRunning, Commands: tt.runningCommands}
			caps := derive.Caps{Agents: tt.maxAgents, Commands: tt.maxCommands}
			got := derive.LaunchPlan(tt.candidates, load, caps, tt.spendPaused)
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("LaunchPlan(%+v, %+v, paused %t) mismatch (-want +got):\n%s",
					load, caps, tt.spendPaused, diff)
			}
		})
	}
}
