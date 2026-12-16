package derive_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func authorised(derive.Ticket) derive.LaunchTicket {
	return derive.LaunchTicket{LaunchID: 1, Tickets: 1}
}

func TestSnapshot_LaunchAfter(t *testing.T) {
	t.Parallel()

	first := ticket("1", "cc-1-first")
	second := ticket("2", "cc-2-second")
	third := ticket("3", "cc-3-third")
	live := 4242

	tests := []struct {
		name  string
		rules derive.Rules
		in    derive.Input
		want  []derive.TicketURL
	}{
		{
			name:  "an authorised, unlocked ticket with no run launches",
			rules: derive.Rules{MaxAgents: 2},
			in: derive.Input{
				Tickets:     []derive.Ticket{first},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: authorised(first)},
			},
			want: []derive.TicketURL{first.URL},
		},
		{
			name:  "a ticket outside every launch never launches",
			rules: derive.Rules{MaxAgents: 2},
			in:    derive.Input{Tickets: []derive.Ticket{first}},
		},
		{
			name:  "an edited prompt no longer matches what was authorised",
			rules: derive.Rules{MaxAgents: 2},
			in: derive.Input{
				Tickets: []derive.Ticket{first},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{
					first.URL: {LaunchID: 1, Tickets: 1, PromptHash: "stale"},
				},
			},
		},
		{
			name:  "a ticket that already has a run does not launch again",
			rules: derive.Rules{MaxAgents: 2},
			in: derive.Input{
				Tickets:     []derive.Ticket{first},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: authorised(first)},
				Runs:        map[derive.TicketURL]derive.RunSummary{first.URL: {ID: 1, Outcome: option.Some(derive.OutcomePush)}},
			},
		},
		{
			name:  "a live run takes one of the free slots",
			rules: derive.Rules{MaxAgents: 2},
			in: derive.Input{
				Tickets: []derive.Ticket{first, second, third},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{
					second.URL: authorised(second), third.URL: authorised(third),
				},
				Runs: map[derive.TicketURL]derive.RunSummary{first.URL: {ID: 1, Pgid: option.Some(live)}},
			},
			want: []derive.TicketURL{second.URL},
		},
		{
			name:  "the five-hour reading at the limit pauses every launch",
			rules: derive.Rules{MaxAgents: 2, SpendLimit5h: 80},
			in: derive.Input{
				Tickets:     []derive.Ticket{first},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: authorised(first)},
				FiveHour:    0.8,
			},
		},
		{
			name:  "a reading below the limit launches",
			rules: derive.Rules{MaxAgents: 2, SpendLimit5h: 80},
			in: derive.Input{
				Tickets:     []derive.Ticket{first},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: authorised(first)},
				FiveHour:    0.5,
			},
			want: []derive.TicketURL{first.URL},
		},
		{
			name:  "the owner's pause stops every launch below the usage limit",
			rules: derive.Rules{MaxAgents: 2, SpendLimit5h: 80},
			in: derive.Input{
				Tickets:      []derive.Ticket{first},
				Memberships:  map[derive.TicketURL]derive.LaunchTicket{first.URL: authorised(first)},
				LaunchPaused: option.Some(time.Date(2026, 8, 20, 9, 0, 0, 0, time.UTC)),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if diff := cmp.Diff(tt.want, deriveSnap(tt.rules, tt.in).LaunchAfter(nil), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("LaunchAfter(nil) mismatch (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("counts agents started this tick", func(t *testing.T) {
		t.Parallel()
		in := derive.Input{
			Tickets: []derive.Ticket{first, second},
			Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: authorised(first),
				second.URL: authorised(second)},
		}
		snap := derive.Rules{MaxAgents: 1}.Derive(in)

		if diff := cmp.Diff([]derive.TicketURL{first.URL}, snap.LaunchAfter(nil)); diff != "" {
			t.Errorf("LaunchAfter(nil) mismatch (-want +got):\n%s", diff)
		}
		if got := snap.LaunchAfter([]derive.TicketURL{first.URL}); len(got) != 0 {
			t.Errorf("LaunchAfter(spawned first) = %v, want none", got)
		}
	})
}

func TestSnapshot_LaunchQueue(t *testing.T) {
	t.Parallel()

	first := ticket("1", "cc-1-first")
	second := ticket("2", "cc-2-second")
	in := derive.Input{
		Tickets: []derive.Ticket{first, second},
		Memberships: map[derive.TicketURL]derive.LaunchTicket{
			first.URL: authorised(first), second.URL: authorised(second),
		},
		LaunchPaused: option.Some(time.Date(2026, 8, 20, 9, 0, 0, 0, time.UTC)),
	}
	snap := derive.Rules{MaxAgents: 1}.Derive(in)

	if diff := cmp.Diff([]derive.TicketURL{first.URL, second.URL}, snap.LaunchQueue()); diff != "" {
		t.Errorf("LaunchQueue() mismatch (-want +got):\n%s", diff)
	}
	open := derive.Rules{MaxAgents: 2}.Derive(derive.Input{Tickets: in.Tickets, Memberships: in.Memberships})
	if diff := cmp.Diff(open.LaunchAfter(nil), open.LaunchQueue()); diff != "" {
		t.Errorf("LaunchQueue() differs from the order LaunchAfter(nil) launches (-want +got):\n%s", diff)
	}
}

func TestSnapshot_RedBlocker(t *testing.T) {
	t.Parallel()

	parent := ticket("1", "cc-1-parent")
	child := ticket("2", "cc-2-child", parent.URL)
	rules := derive.Rules{
		MaxAgents: 2,
		Stacking:  map[string]bool{"r": true},
		Checks:    map[string]verdict.Predicate{"r": {Success: "CI"}},
	}
	pushedAt := time.Date(2026, 8, 20, 11, 0, 0, 0, time.UTC)
	input := func(conclusion string, childRun bool) derive.Input {
		in := derive.Input{
			Tickets: []derive.Ticket{parent, child},
			Memberships: map[derive.TicketURL]derive.LaunchTicket{
				parent.URL: authorised(parent), child.URL: authorised(child),
			},
			Obs: derive.Observation{
				PRs: map[derive.BranchRef]derive.PR{
					key(parent.Branch): {
						State: derive.Open, HeadOid: "tip",
						Checks: map[string]derive.CheckState{"CI": {Status: "COMPLETED", Conclusion: conclusion}},
					},
				},
				BranchTips: map[derive.BranchRef]derive.SHA{key("main"): "main-tip"},
			},
			Runs: map[derive.TicketURL]derive.RunSummary{parent.URL: pushedRun()},
			Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{
				parent.URL: {PushedTip: "tip", BaseBranch: "main", BaseSHAAtPush: "main-tip", PushedAt: pushedAt},
			}},
		}
		if childRun {
			in.Runs[child.URL] = pushedRun()
		}
		return in
	}

	t.Run("a child with no run waits while the blocker's CI is red", func(t *testing.T) {
		t.Parallel()
		snap := deriveSnap(rules, input("FAILURE", false))

		if got := snap.LaunchAfter(nil); len(got) != 0 {
			t.Errorf("LaunchAfter(nil) = %v, want none", got)
		}
		got := entry(t, snap, child.URL)
		want := derive.Reason("waiting on " + string(parent.URL) + "'s CI")
		if got.State != derive.Queued || got.Reason != want {
			t.Errorf("child = %v %q, want %v %q", got.State, got.Reason, derive.Queued, want)
		}
	})

	t.Run("the child launches once the blocker's CI is green", func(t *testing.T) {
		t.Parallel()
		got := deriveSnap(rules, input("SUCCESS", false)).LaunchAfter(nil)

		if diff := cmp.Diff([]derive.TicketURL{child.URL}, got); diff != "" {
			t.Errorf("LaunchAfter(nil) mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a child that already ran keeps its unlock", func(t *testing.T) {
		t.Parallel()
		got := entry(t, deriveSnap(rules, input("FAILURE", true)), child.URL)

		if !got.Unlock.Unlocked {
			t.Errorf("child.Unlock.Unlocked = false, want true")
		}
	})

	t.Run("the entry names the red blocker so a re-run can be refused", func(t *testing.T) {
		t.Parallel()
		got := entry(t, deriveSnap(rules, input("FAILURE", true)), child.URL)

		if got.RedBlocker != parent.URL {
			t.Errorf("child.RedBlocker = %q, want %q", got.RedBlocker, parent.URL)
		}
	})
}

func TestSnapshot_BlockerLandedOffBase(t *testing.T) {
	t.Parallel()

	parent := ticket("1", "cc-1-parent")
	child := ticket("2", "cc-2-child", parent.URL)
	build := func(baseRef string) derive.Entry {
		in := derive.Input{
			Tickets:     []derive.Ticket{parent, child},
			Memberships: map[derive.TicketURL]derive.LaunchTicket{child.URL: authorised(child)},
			Obs: derive.Observation{PRs: map[derive.BranchRef]derive.PR{
				key(parent.Branch): {State: derive.Merged, BaseRef: baseRef},
			}},
		}
		return entry(t, deriveSnap(derive.Rules{MaxAgents: 2}, in), child.URL)
	}

	t.Run("a blocker merged into a feature branch does not unlock the child", func(t *testing.T) {
		t.Parallel()
		got := build("feat/x")

		want := derive.Reason("blocked by sandbox://CC-1: cc-1-parent merged into feat/x, not main")
		if got.Unlock.Unlocked || got.Unlock.Reason != want {
			t.Errorf("child unlock = %v %q, want blocked %q", got.Unlock.Unlocked, got.Unlock.Reason, want)
		}
	})

	t.Run("a blocker merged into main unlocks the child", func(t *testing.T) {
		t.Parallel()
		if got := build("main"); !got.Unlock.Unlocked {
			t.Errorf("child unlock = %q, want unlocked", got.Unlock.Reason)
		}
	})
}

func TestSnapshot_LaunchContext(t *testing.T) {
	t.Parallel()

	first := ticket("1", "cc-1-first")
	withContext := first
	withContext.LaunchContext = "prefer table tests"
	choice := workflow.AgentChoice{Model: "opus", Effort: option.Some(workflow.EffortHigh)}
	rules := derive.Rules{MaxAgents: 2}

	t.Run("a launch authorised with its context launches and carries its choice", func(t *testing.T) {
		t.Parallel()
		member := authorised(withContext)
		member.Context, member.Choice = withContext.LaunchContext, choice
		snap := deriveSnap(rules, derive.Input{
			Tickets:     []derive.Ticket{first},
			Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: member},
		})

		if diff := cmp.Diff([]derive.TicketURL{first.URL}, snap.LaunchAfter(nil)); diff != "" {
			t.Errorf("LaunchAfter(nil) mismatch (-want +got):\n%s", diff)
		}
		got := entry(t, snap, first.URL).Ticket
		if got.LaunchContext != withContext.LaunchContext || got.Choice != choice {
			t.Errorf("Entry(%s).Ticket = %+v, want context %q and choice %+v",
				first.URL, got, withContext.LaunchContext, choice)
		}
	})

	t.Run("a launch binds the factory hash", func(t *testing.T) {
		t.Parallel()
		factory := func(prompt string) workflow.Workflow {
			return workflow.Workflow{
				Ref: workflow.Ref{Name: "v0", Revision: 1}, Hash: "hash-of-" + prompt,
				Steps: []workflow.Step{{Name: "implement", Prompt: prompt}},
			}
		}
		launched := factory("Build it.")
		member := derive.LaunchTicket{LaunchID: 1, Tickets: 1, Workflow: launched.Ref, PromptHash: launched.Hash}
		launchable := func(current workflow.Workflow) []derive.TicketURL {
			return deriveSnap(rules, derive.Input{
				Tickets:     []derive.Ticket{first},
				Memberships: map[derive.TicketURL]derive.LaunchTicket{first.URL: member},
				Workflows:   map[workflow.Ref]workflow.Workflow{current.Ref: current},
			}).LaunchAfter(nil)
		}

		if diff := cmp.Diff([]derive.TicketURL{first.URL}, launchable(launched)); diff != "" {
			t.Errorf("LaunchAfter(nil) on the launched factory mismatch (-want +got):\n%s", diff)
		}
		if got := launchable(factory("Build it differently.")); len(got) != 0 {
			t.Errorf("LaunchAfter(nil) after the factory's prompt changed = %v, want none", got)
		}
	})
}

func TestPreviewRow_Bind(t *testing.T) {
	t.Parallel()

	first := ticket("1", "cc-1-first")
	snap := deriveSnap(derive.Rules{}, derive.Input{Tickets: []derive.Ticket{first}})
	rows, err := snap.Preview([]derive.TicketURL{first.URL})
	if err != nil {
		t.Fatalf("Preview(%v) error = %v", first.URL, err)
	}
	wf := workflow.Workflow{Hash: "factory-hash", Steps: []workflow.Step{{Name: "implement", Prompt: "Build it."}}}

	t.Run("hashes the factory and shows the first step's prompt with the launch context", func(t *testing.T) {
		t.Parallel()
		got, err := rows[0].Bind(wf, "prefer table tests")
		if err != nil {
			t.Fatalf("Bind() error = %v", err)
		}
		if got.PromptHash != "factory-hash" {
			t.Errorf("Bind().PromptHash = %q, want the factory's hash", got.PromptHash)
		}
		for _, want := range []string{"Build it.", string(first.URL), "prefer table tests"} {
			if !strings.Contains(got.Prompt, want) {
				t.Errorf("Bind().Prompt = %q, want it to contain %q", got.Prompt, want)
			}
		}
	})

	t.Run("refuses a factory with no steps", func(t *testing.T) {
		t.Parallel()
		if _, err := rows[0].Bind(workflow.Workflow{}, ""); !errors.Is(err, derive.ErrNoWorkflow) {
			t.Errorf("Bind(empty) error = %v, want ErrNoWorkflow", err)
		}
	})
}

func TestSnapshot_Entry(t *testing.T) {
	t.Parallel()

	root := ticket("1", "cc-1-first")
	member := authorised(root)
	row := derive.PushRow{PushedTip: "abc", BaseBranch: "main"}
	snap := deriveSnap(derive.Rules{}, derive.Input{
		Tickets:     []derive.Ticket{root},
		Memberships: map[derive.TicketURL]derive.LaunchTicket{root.URL: member},
		Verdict:     derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{root.URL: row}},
	})

	got := entry(t, snap, root.URL)
	if got.PromptHash != member.PromptHash {
		t.Errorf("Entry(%s).PromptHash = %q, want %q", root.URL, got.PromptHash, member.PromptHash)
	}
	if !got.LastPush.IsSome() {
		t.Fatalf("Entry(%s).LastPush = none, want %v", root.URL, row)
	}
	if diff := cmp.Diff(row, got.LastPush.Unwrap()); diff != "" {
		t.Errorf("Entry(%s).LastPush mismatch (-want +got):\n%s", root.URL, diff)
	}

	t.Run("an unknown ticket", func(t *testing.T) {
		t.Parallel()
		if _, ok := snap.Entry("sandbox://CC-404"); ok {
			t.Error("Entry(sandbox://CC-404) ok = true, want false")
		}
	})
}

func TestSnapshot_Pause(t *testing.T) {
	t.Parallel()

	since := time.Date(2026, 8, 20, 9, 0, 0, 0, time.UTC)
	rules := derive.Rules{SpendLimit5h: 80}
	tests := []struct {
		name string
		in   derive.Input
		want option.Option[derive.Pause]
	}{
		{name: "neither pause is set", want: option.None[derive.Pause]()},
		{
			name: "usage at the limit",
			in:   derive.Input{FiveHour: 0.8},
			want: option.Some(derive.Pause{Cause: derive.PauseUsage}),
		},
		{
			name: "owner only",
			in:   derive.Input{LaunchPaused: option.Some(since)},
			want: option.Some(derive.Pause{Cause: derive.PauseOwner, Since: since}),
		},
		{
			name: "owner outranks usage",
			in:   derive.Input{FiveHour: 0.9, LaunchPaused: option.Some(since)},
			want: option.Some(derive.Pause{Cause: derive.PauseOwner, Since: since}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := deriveSnap(rules, tt.in).Pause()
			if got.IsSome() != tt.want.IsSome() || got.UnwrapOr(derive.Pause{}) != tt.want.UnwrapOr(derive.Pause{}) {
				t.Errorf("Pause() = %v, want %v", got, tt.want)
			}
		})
	}
}
