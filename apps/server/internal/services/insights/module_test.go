package insights_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/insights/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestModule_Ticket(t *testing.T) {
	t.Parallel()
	facts := derive.TicketFacts{Runs: []derive.RunFact{{ID: 1, Kind: "agent", Tokens: 1500}}}
	mod := insights.Build(insights.Deps{Store: &cannedStore{ticket: facts}, Clock: fixedClock{now}})

	report, err := mod.Ticket(t.Context(), "https://github.com/acme/alpha/issues/7", spend.Result{})
	if err != nil {
		t.Fatalf("Ticket: %v", err)
	}
	if report.Tokens != 1500 {
		t.Errorf("Ticket tokens = %d, want 1500", report.Tokens)
	}
}
