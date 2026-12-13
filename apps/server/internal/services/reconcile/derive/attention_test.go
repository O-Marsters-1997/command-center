package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestRules_DeriveAttention(t *testing.T) {
	t.Parallel()

	tk := ticket("1", "cc-1-first")
	blocked := ticket("2", "cc-2-second", tk.URL)
	tests := []struct {
		name    string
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
			run:  option.Some(derive.RunSummary{Outcome: option.Some(derive.OutcomePush)}),
			want: derive.AttentionNone,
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := derive.Input{Tickets: tt.tickets}
			if run, ok := tt.run.Get(); ok {
				in.Runs = map[derive.TicketURL]derive.RunSummary{tk.URL: run}
			}
			if got := entry(t, deriveSnap(derive.Rules{}, in), tt.url).Attention; got != tt.want {
				t.Errorf("attention = %q, want %q", got, tt.want)
			}
		})
	}
}
