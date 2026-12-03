package derive_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestSnapshot_SlotFree(t *testing.T) {
	t.Parallel()

	first, second := ticket("1", "cc-1-first"), ticket("2", "cc-2-second")
	oneAgent := map[derive.TicketURL]derive.RunSummary{first.URL: {ID: 1, Pgid: option.Some(4242)}}
	twoAgents := map[derive.TicketURL]derive.RunSummary{
		first.URL:  {ID: 1, Pgid: option.Some(4242)},
		second.URL: {ID: 2, Pgid: option.Some(4243)},
	}
	oneCommand := map[derive.TicketURL]derive.VerifyFact{first.URL: {Alive: true}}

	tests := []struct {
		name    string
		in      derive.Input
		command bool
		started derive.Load
		want    bool
	}{
		{name: "an idle agent lane is free", want: true},
		{name: "a live agent below the cap leaves a slot", in: derive.Input{Runs: oneAgent}, want: true},
		{name: "live agents at the cap fill the lane", in: derive.Input{Runs: twoAgents}},
		{name: "agents started this tick fill the lane", in: derive.Input{Runs: oneAgent}, started: derive.Load{Agents: 1}},
		{name: "commands started this tick leave the agent lane alone", started: derive.Load{Commands: 5}, want: true},
		{name: "an idle command lane is free", command: true, want: true},
		{name: "a live command fills the command lane", in: derive.Input{Verifies: oneCommand}, command: true},
		{name: "a live command leaves the agent lane alone", in: derive.Input{Verifies: oneCommand}, want: true},
		{name: "commands started this tick fill the command lane", command: true, started: derive.Load{Commands: 1}},
		{name: "agents started leave the command lane alone", command: true, started: derive.Load{Agents: 5}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.in.Tickets = []derive.Ticket{first, second}
			snap := derive.Rules{MaxAgents: 2, MaxVerifies: 1}.Derive(tt.in)
			if got := snap.SlotFree(tt.command, tt.started); got != tt.want {
				t.Errorf("SlotFree(command=%t, %+v) = %t, want %t", tt.command, tt.started, got, tt.want)
			}
		})
	}
}
