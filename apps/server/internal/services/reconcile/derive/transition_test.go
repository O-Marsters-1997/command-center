package derive_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func TestSnapshot_Transitions(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1")
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	mergedAt := now.Add(-time.Hour)
	green := derive.CheckState{Status: "COMPLETED", Conclusion: "SUCCESS"}
	red := derive.CheckState{Status: "COMPLETED", Conclusion: "FAILURE"}
	running := derive.CheckState{Status: "IN_PROGRESS"}
	withPR := func(pr derive.PR) derive.Observation {
		return derive.Observation{PRs: map[derive.BranchRef]derive.PR{key(tk.Branch): pr}}
	}

	tests := []struct {
		name string
		in   derive.Input
		want []derive.Transition
	}{
		{
			name: "a pull request seen for the first time opens",
			in:   derive.Input{Obs: withPR(derive.PR{Number: 7, State: derive.Open})},
			want: []derive.Transition{{
				Ticket: tk.URL, Kind: derive.TransitionOpened, At: now, Detail: "PR #7 https://github.com/r/pull/7",
			}},
		},
		{
			name: "a pull request already in the previous observation is not new",
			in: derive.Input{
				Obs:  withPR(derive.PR{Number: 7, State: derive.Open}),
				Prev: withPR(derive.PR{Number: 7, State: derive.Open}),
			},
		},
		{
			name: "an opened event already recorded is not repeated",
			in: derive.Input{
				Obs:      withPR(derive.PR{Number: 7, State: derive.Open}),
				Recorded: map[derive.TicketURL]derive.Recorded{tk.URL: {Opened: true}},
			},
		},
		{
			name: "no pull request records nothing",
			in:   derive.Input{},
		},
		{
			name: "a merged pull request records its merge time",
			in: derive.Input{
				Obs:  withPR(derive.PR{Number: 7, State: derive.Merged, MergedAt: mergedAt}),
				Prev: withPR(derive.PR{Number: 7, State: derive.Open}),
			},
			want: []derive.Transition{{Ticket: tk.URL, Kind: derive.TransitionMerged, At: mergedAt, Detail: "PR #7 merged"}},
		},
		{
			name: "a merge already recorded is not repeated",
			in: derive.Input{
				Obs:      withPR(derive.PR{Number: 7, State: derive.Merged, MergedAt: mergedAt}),
				Prev:     withPR(derive.PR{Number: 7, State: derive.Merged}),
				Recorded: map[derive.TicketURL]derive.Recorded{tk.URL: {Merged: true}},
			},
		},
		{
			name: "a check that finishes lands once, in name order",
			in: derive.Input{
				Obs: withPR(derive.PR{Number: 7, State: derive.Open, Checks: map[string]derive.CheckState{
					"b": red, "a": green, "c": running,
				}}),
				Prev: withPR(derive.PR{Number: 7, State: derive.Open, Checks: map[string]derive.CheckState{"a": running}}),
			},
			want: []derive.Transition{
				{Ticket: tk.URL, Kind: derive.TransitionChecksLanded, At: now, Detail: "a " + verdict.Success.String()},
				{Ticket: tk.URL, Kind: derive.TransitionChecksLanded, At: now, Detail: "b " + verdict.Failure.String()},
			},
		},
		{
			name: "a check that had already finished does not land again",
			in: derive.Input{
				Obs:  withPR(derive.PR{Number: 7, State: derive.Open, Checks: map[string]derive.CheckState{"a": green}}),
				Prev: withPR(derive.PR{Number: 7, State: derive.Open, Checks: map[string]derive.CheckState{"a": red}}),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.in.Now = now
			tt.in.Tickets = []derive.Ticket{tk}
			got := withoutStage(derive.Rules{}.Derive(tt.in).Transitions())
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Transitions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSnapshot_Verdicts(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1")
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	checked := derive.Rules{Checks: map[string]verdict.Predicate{"r": {Success: "CI"}}}
	passing := derive.Observation{PRs: map[derive.BranchRef]derive.PR{key(tk.Branch): {
		Number: 7, State: derive.Open, HeadOid: "tip",
		Checks: map[string]derive.CheckState{"CI": {Status: "COMPLETED", Conclusion: "SUCCESS"}},
	}}}
	base := func() derive.Input {
		return derive.Input{
			Now:     now,
			Tickets: []derive.Ticket{tk},
			Obs:     passing,
			Prev:    passing,
			Runs:    map[derive.TicketURL]derive.RunSummary{tk.URL: {Outcome: option.Some(derive.OutcomePush)}},
			Verdict: derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{
				tk.URL: {PushedTip: "tip", PushedAt: now.Add(-time.Minute)},
			}},
		}
	}

	t.Run("a changed verdict is a transition and is saved", func(t *testing.T) {
		t.Parallel()

		in := base()
		in.LastVerdicts = map[derive.TicketURL]string{tk.URL: "checking"}
		snap := checked.Derive(in)

		got := withoutStage(snap.Transitions())
		if len(got) != 1 || got[0].Kind != derive.TransitionVerdict || got[0].Ticket != tk.URL || got[0].At != now {
			t.Fatalf("Transitions() = %+v, want one verdict transition for %s at %s", got, tk.URL, now)
		}
		want := map[derive.TicketURL]string{tk.URL: verdict.ReviewMe.String()}
		if diff := cmp.Diff(want, snap.Verdicts()); diff != "" {
			t.Errorf("Verdicts() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("an unchanged verdict records nothing", func(t *testing.T) {
		t.Parallel()

		in := base()
		in.LastVerdicts = map[derive.TicketURL]string{tk.URL: verdict.ReviewMe.String()}
		snap := checked.Derive(in)

		if got := withoutStage(snap.Transitions()); len(got) != 0 {
			t.Errorf("Transitions() = %+v, want none", got)
		}
		if diff := cmp.Diff(in.LastVerdicts, snap.Verdicts()); diff != "" {
			t.Errorf("Verdicts() mismatch (-want +got):\n%s", diff)
		}
	})

	skips := []struct {
		name   string
		mutate func(*derive.Input, *derive.Rules)
	}{
		{"a run that did not push", func(in *derive.Input, _ *derive.Rules) {
			in.Runs = map[derive.TicketURL]derive.RunSummary{tk.URL: {Outcome: option.Some(derive.OutcomeFailed)}}
		}},
		{"a refused push", func(in *derive.Input, _ *derive.Rules) {
			in.Pushes = map[derive.TicketURL]derive.PushFact{tk.URL: {Refused: true}}
		}},
		{"a failed push", func(in *derive.Input, _ *derive.Rules) {
			in.Pushes = map[derive.TicketURL]derive.PushFact{tk.URL: {Failed: true}}
		}},
		{"a closed pull request", func(in *derive.Input, _ *derive.Rules) {
			in.Obs = derive.Observation{PRs: map[derive.BranchRef]derive.PR{key(tk.Branch): {Number: 7, State: derive.Closed}}}
			in.Prev = in.Obs
		}},
		{"a repo with no checks predicate", func(_ *derive.Input, r *derive.Rules) { *r = derive.Rules{} }},
	}
	for _, tt := range skips {
		t.Run(tt.name+" has no verdict transition", func(t *testing.T) {
			t.Parallel()

			in, rules := base(), checked
			tt.mutate(&in, &rules)
			if got := withoutStage(rules.Derive(in).Transitions()); len(got) != 0 {
				t.Errorf("Transitions() = %+v, want none", got)
			}
		})
	}
}

func withoutStage(ts []derive.Transition) []derive.Transition {
	var out []derive.Transition
	for _, tr := range ts {
		if tr.Kind != derive.TransitionStage && tr.Kind != derive.TransitionState {
			out = append(out, tr)
		}
	}
	return out
}

func TestSnapshot_StageEntered(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1")
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	earlier := now.Add(-time.Hour)
	stage := derive.Rules{}.Derive(derive.Input{Now: now, Tickets: []derive.Ticket{tk}}).Entries[0].State.Stage()

	t.Run("a stage change emits one transition and stamps the entry", func(t *testing.T) {
		t.Parallel()

		in := derive.Input{Now: now, Tickets: []derive.Ticket{tk}, Recorded: map[derive.TicketURL]derive.Recorded{
			tk.URL: {Stage: derive.StageMerged, StageSince: option.Some(earlier)},
		}}
		snap := derive.Rules{}.Derive(in)

		want := []derive.Transition{{Ticket: tk.URL, Kind: derive.TransitionStage, At: now, Detail: string(stage)}}
		if diff := cmp.Diff(want, onlyKind(snap.Transitions(), derive.TransitionStage)); diff != "" {
			t.Errorf("Transitions() mismatch (-want +got):\n%s", diff)
		}
		if got := snap.Entries[0].StageSince; got != option.Some(now) {
			t.Errorf("StageSince = %v, want %v", got, now)
		}
	})

	t.Run("an unchanged stage emits nothing and keeps the recorded time", func(t *testing.T) {
		t.Parallel()

		in := derive.Input{Now: now, Tickets: []derive.Ticket{tk}, Recorded: map[derive.TicketURL]derive.Recorded{
			tk.URL: {Stage: stage, StageSince: option.Some(earlier)},
		}}
		snap := derive.Rules{}.Derive(in)

		if got := onlyKind(snap.Transitions(), derive.TransitionStage); len(got) != 0 {
			t.Errorf("stage transitions = %+v, want none", got)
		}
		if got := snap.Entries[0].StageSince; got != option.Some(earlier) {
			t.Errorf("StageSince = %v, want %v", got, earlier)
		}
	})
}

func onlyKind(ts []derive.Transition, kind derive.TransitionKind) []derive.Transition {
	var out []derive.Transition
	for _, tr := range ts {
		if tr.Kind == kind {
			out = append(out, tr)
		}
	}
	return out
}

func TestSnapshot_StateEntered(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1")
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	earlier := now.Add(-time.Hour)
	entry := derive.Rules{}.Derive(derive.Input{Now: now, Tickets: []derive.Ticket{tk}}).Entries[0]
	recorded := func(state derive.State) derive.Input {
		return derive.Input{Now: now, Tickets: []derive.Ticket{tk}, Recorded: map[derive.TicketURL]derive.Recorded{
			tk.URL: {State: state, StateSince: option.Some(earlier)},
		}}
	}

	t.Run("a state change emits the state and its reason and stamps the entry", func(t *testing.T) {
		t.Parallel()

		snap := derive.Rules{}.Derive(recorded(derive.Running))

		want := []derive.Transition{{
			Ticket: tk.URL, Kind: derive.TransitionState, At: now, Detail: entry.State.String() + ": " + string(entry.Reason),
		}}
		if diff := cmp.Diff(want, onlyKind(snap.Transitions(), derive.TransitionState)); diff != "" {
			t.Errorf("state transitions mismatch (-want +got):\n%s", diff)
		}
		if got := snap.Entries[0].StateSince; got != option.Some(now) {
			t.Errorf("StateSince = %v, want %v", got, now)
		}
	})

	t.Run("an unchanged state emits nothing and keeps the recorded time", func(t *testing.T) {
		t.Parallel()

		snap := derive.Rules{}.Derive(recorded(entry.State))

		if got := onlyKind(snap.Transitions(), derive.TransitionState); len(got) != 0 {
			t.Errorf("state transitions = %+v, want none", got)
		}
		if got := snap.Entries[0].StateSince; got != option.Some(earlier) {
			t.Errorf("StateSince = %v, want %v", got, earlier)
		}
	})
}
