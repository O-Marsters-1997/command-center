package settings_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestOwner_FollowUp(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		owner settings.Owner
		want  settings.FollowUp
	}{
		{name: "nothing set", want: settings.FollowUp{Model: config.AgentModel, Effort: workflow.EffortMedium}},
		{
			name:  "both set",
			owner: settings.Owner{FollowUpModel: option.Some("opus"), FollowUpEffort: option.Some(workflow.EffortMedium)},
			want:  settings.FollowUp{Model: "opus", Effort: workflow.EffortMedium},
		},
		{
			name:  "a model no longer offered",
			owner: settings.Owner{FollowUpModel: option.Some("retired")},
			want:  settings.FollowUp{Model: config.AgentModel, Effort: workflow.EffortMedium},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, tt.owner.FollowUp()); diff != "" {
				t.Errorf("FollowUp() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOwner_With(t *testing.T) {
	t.Parallel()
	got, err := settings.Owner{}.With(settings.FollowUpEffort, "medium")
	if err != nil || got.FollowUpEffort != option.Some(workflow.EffortMedium) {
		t.Errorf("With(effort, medium) = %v, %v, want medium", got.FollowUpEffort, err)
	}
	withPlan, err := settings.Owner{}.With(settings.SubscriptionPlan, "Max 20x")
	if err != nil || withPlan.Plan != option.Some(spend.Max20x) {
		t.Errorf("With(plan, Max 20x) = %v, %v, want Max 20x", withPlan.Plan, err)
	}
	if got := withPlan.Without(settings.SubscriptionPlan); got.Plan.IsSome() {
		t.Errorf("Without(plan) left %v", got.Plan)
	}
	for _, tt := range []struct {
		key settings.Key
		raw string
	}{
		{settings.FollowUpEffort, "extreme"},
		{settings.FollowUpModel, "retired"},
		{settings.SubscriptionPlan, "Team"},
	} {
		if _, err := (settings.Owner{}).With(tt.key, tt.raw); err == nil {
			t.Errorf("With(%s, %q) succeeded, want an error", tt.key, tt.raw)
		}
	}
	if got := got.Without(settings.FollowUpEffort); got.FollowUpEffort.IsSome() {
		t.Errorf("Without(effort) left %v", got.FollowUpEffort)
	}
}
