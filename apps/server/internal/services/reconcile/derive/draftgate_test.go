package derive_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func TestDraftGate(t *testing.T) {
	t.Parallel()

	blocker := derive.Ticket{URL: "sandbox://PLA-40", Repo: "services", Branch: "pla-40"}
	gating := []derive.Ticket{blocker}

	tests := []struct {
		name         string
		gating       []derive.Ticket
		prs          map[string]derive.PRState
		verdictGreen bool
		wantDraft    bool
		reasonHas    []string
	}{
		{
			name: "blocker unmerged, verdict red", gating: gating,
			prs: map[string]derive.PRState{"pla-40": derive.Open}, wantDraft: true,
		},
		{
			name: "blocker unmerged, verdict green", gating: gating,
			prs: map[string]derive.PRState{"pla-40": derive.Open}, verdictGreen: true, wantDraft: true,
		},
		{
			name: "blocker merged, verdict red", gating: gating,
			prs: map[string]derive.PRState{"pla-40": derive.Merged}, wantDraft: true,
		},
		{
			name: "blocker merged, verdict green", gating: gating,
			prs: map[string]derive.PRState{"pla-40": derive.Merged}, verdictGreen: true,
		},
		{
			name: "an absent gating blocker stays draft and is named", gating: gating,
			prs: map[string]derive.PRState{}, verdictGreen: true, wantDraft: true,
			reasonHas: []string{"sandbox://PLA-40"},
		},
		{
			name: "a blocker closed without merging never readies", gating: gating,
			prs: map[string]derive.PRState{"pla-40": derive.Closed}, verdictGreen: true, wantDraft: true,
			reasonHas: []string{"sandbox://PLA-40", "closed"},
		},
		{
			name: "no gating blockers and a green verdict is ready",
			prs:  map[string]derive.PRState{}, verdictGreen: true,
		},
		{
			name: "no gating blockers and a red verdict waits on its own checks",
			prs:  map[string]derive.PRState{}, wantDraft: true,
			reasonHas: []string{"waiting on its own checks"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			draft, reason := derive.DraftGate(tt.gating, tt.prs, tt.verdictGreen)
			if draft != tt.wantDraft {
				t.Errorf("DraftGate(%v, green %t) draft = %t, want %t (reason %q)",
					tt.prs, tt.verdictGreen, draft, tt.wantDraft, reason)
			}
			if reason == "" {
				t.Errorf("DraftGate(%v, green %t) reason = \"\", want one", tt.prs, tt.verdictGreen)
			}
			for _, want := range tt.reasonHas {
				if !strings.Contains(string(reason), want) {
					t.Errorf("DraftGate(%v, green %t) reason = %q, want it to name %q", tt.prs, tt.verdictGreen, reason, want)
				}
			}
		})
	}
}

func TestGatingBlockers(t *testing.T) {
	t.Parallel()

	sameRepo := derive.Ticket{URL: "sandbox://CC-1", Repo: "cc-sandbox", Branch: "cc-1"}
	crossRepo := derive.Ticket{URL: "sandbox://PLA-40", Repo: "services", Branch: "pla-40"}
	consumer := derive.Ticket{
		URL: "sandbox://CC-2", Repo: "cc-sandbox", Branch: "cc-2",
		BlockedBy: []derive.TicketURL{"sandbox://CC-1", "sandbox://PLA-40"},
	}
	byURL := map[derive.TicketURL]derive.Ticket{
		sameRepo.URL:  sameRepo,
		crossRepo.URL: crossRepo,
		consumer.URL:  consumer,
	}

	if diff := cmp.Diff([]derive.Ticket{crossRepo}, derive.GatingBlockers(consumer, byURL),
		cmpopts.EquateComparable(workflow.AgentChoice{})); diff != "" {
		t.Errorf("GatingBlockers(%s) mismatch (-want +got):\n%s", consumer.URL, diff)
	}
}
