package derive_test

import (
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func TestRules_DeriveAttention(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	blocked := ticket("2", "cc-2-second", tk.URL)
	pushed := option.Some(derive.RunSummary{Outcome: option.Some(derive.OutcomePush)})
	checks := derive.Rules{Checks: map[string]verdict.Predicate{"r": {Success: "ci"}}}
	manual := derive.Rules{Raise: map[string]derive.RaiseMode{"r": derive.RaiseManual}}
	pushRow := derive.PushRow{PushedTip: "tip", BaseBranch: "main", BaseSHAAtPush: "old", PushedAt: time.Unix(1000, 0)}
	openPR := func(conclusion string) derive.Observation {
		obs := derive.NewObservation(time.Time{})
		obs.PRs[tk.Ref()] = derive.PR{
			Number: 1, State: derive.Open, HeadOid: "tip",
			Checks: map[string]derive.CheckState{"ci": {Status: "COMPLETED", Conclusion: conclusion}},
		}
		return obs
	}
	tests := []struct {
		name    string
		rules   derive.Rules
		obs     derive.Observation
		tickets []derive.Ticket
		run     option.Option[derive.RunSummary]
		url     derive.TicketURL
		want    derive.Attention
	}{
		{name: "ready needs no one", tickets: []derive.Ticket{tk}, url: tk.URL, want: derive.AttentionNone},
		{
			name: "blocked needs no one", tickets: []derive.Ticket{tk, blocked}, url: blocked.URL,
			want: derive.AttentionNone,
		},
		{
			name: "a pushed run waiting to push needs no one", tickets: []derive.Ticket{tk}, url: tk.URL,
			run: pushed, want: derive.AttentionNone,
		},
		{
			name: "a failed run is stuck", tickets: []derive.Ticket{tk}, url: tk.URL,
			run:  option.Some(derive.RunSummary{Outcome: option.Some(derive.OutcomeFailed)}),
			want: derive.AttentionStuck,
		},
		{
			name: "a question is asked", tickets: []derive.Ticket{tk}, url: tk.URL,
			run:  option.Some(derive.RunSummary{Outcome: option.Some(derive.OutcomeAsked), Question: "which db?"}),
			want: derive.AttentionAsked,
		},
		{
			name: "green checks on an open PR are review", rules: checks, obs: openPR("SUCCESS"),
			tickets: []derive.Ticket{tk}, url: tk.URL, run: pushed, want: derive.AttentionReview,
		},
		{
			name: "red checks on an open PR are stuck", rules: checks, obs: openPR("FAILURE"),
			tickets: []derive.Ticket{tk}, url: tk.URL, run: pushed, want: derive.AttentionStuck,
		},
		{
			name: "a manual raise with no PR is housekeeping", rules: manual,
			tickets: []derive.Ticket{tk}, url: tk.URL, run: pushed, want: derive.AttentionHousekeeping,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := derive.Input{Tickets: tt.tickets, Obs: tt.obs}
			if run, ok := tt.run.Get(); ok {
				in.Runs = map[derive.TicketURL]derive.RunSummary{tk.URL: run}
			}
			if len(tt.obs.PRs) > 0 {
				in.Verdict = derive.VerdictFacts{PushRows: map[derive.TicketURL]derive.PushRow{tk.URL: pushRow}}
			}
			if got := entry(t, deriveSnap(tt.rules, in), tt.url).Attention; got != tt.want {
				t.Errorf("attention = %q, want %q", got, tt.want)
			}
		})
	}
}
