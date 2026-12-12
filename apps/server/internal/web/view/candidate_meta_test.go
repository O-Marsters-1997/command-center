package view

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestCandidateMeta(t *testing.T) {
	t.Parallel()
	blocked := reconcile.Ticket{Repo: "acme/web", BlockedBy: []string{"gh://acme/web/212", "gh://acme/web/215"}}
	tests := []struct {
		name   string
		label  derive.PreviewLabel
		ticket reconcile.Ticket
		want   string
	}{
		{"ready ticket shows its repo", derive.Now, blocked, "acme/web"},
		{"on-unlock ticket names its blockers", derive.OnUnlock, blocked, "Waits on #212, #215"},
		{"on-unlock without blockers shows its repo", derive.OnUnlock, reconcile.Ticket{Repo: "acme/web"}, "acme/web"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := candidateMeta(tt.label, tt.ticket); got != tt.want {
				t.Errorf("candidateMeta(%v) = %q, want %q", tt.label, got, tt.want)
			}
		})
	}
}
