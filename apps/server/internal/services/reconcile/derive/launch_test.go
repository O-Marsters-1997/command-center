package derive_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func runStep(command bool) workflow.Next {
	return workflow.Next{Kind: workflow.NextRun, Step: option.Some(workflow.Step{Name: "s", Command: command})}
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
