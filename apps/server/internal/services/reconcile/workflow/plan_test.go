package workflow_test

import (
	"errors"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func ticket(key string, blockedBy ...string) workflow.PlannedTicket {
	return workflow.PlannedTicket{Key: key, Repo: "o/r", Title: key, BlockedBy: blockedBy}
}

func TestPlanFile_Validate(t *testing.T) {
	t.Parallel()

	t.Run("accepts a closed plan", func(t *testing.T) {
		t.Parallel()
		p := workflow.PlanFile{Tickets: []workflow.PlannedTicket{
			ticket("a"), ticket("b", "a"), ticket("c", "a", "b", "https://github.com/o/r/issues/9"),
		}}
		if err := p.Validate(); err != nil {
			t.Errorf("Validate() = %v, want nil", err)
		}
	})

	refused := []struct {
		name string
		plan workflow.PlanFile
	}{
		{name: "empty", plan: workflow.PlanFile{}},
		{name: "no key", plan: workflow.PlanFile{Tickets: []workflow.PlannedTicket{ticket("")}}},
		{name: "no title", plan: workflow.PlanFile{Tickets: []workflow.PlannedTicket{{Key: "a", Repo: "o/r"}}}},
		{name: "repeated key", plan: workflow.PlanFile{Tickets: []workflow.PlannedTicket{ticket("a"), ticket("a")}}},
		{name: "dangling blocker", plan: workflow.PlanFile{Tickets: []workflow.PlannedTicket{ticket("a", "zzz")}}},
		{name: "cycle", plan: workflow.PlanFile{Tickets: []workflow.PlannedTicket{ticket("a", "b"), ticket("b", "a")}}},
		{name: "self blocker", plan: workflow.PlanFile{Tickets: []workflow.PlannedTicket{ticket("a", "a")}}},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var planErr *workflow.PlanError
			if err := tt.plan.Validate(); !errors.As(err, &planErr) {
				t.Errorf("Validate() = %v, want *PlanError", err)
			}
		})
	}
}
