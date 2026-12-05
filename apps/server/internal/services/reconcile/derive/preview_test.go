package derive_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestLabelFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		unlock         derive.Unlock
		slice          map[derive.TicketURL]bool
		activeLaunchID int64
		conflictedBase string
		wantLabel      derive.PreviewLabel
		reasonNames    string
	}{
		{
			name:      "an unlocked row starts now",
			unlock:    noBlockers,
			slice:     map[derive.TicketURL]bool{},
			wantLabel: derive.Now,
		},
		{
			name:        "every blocker present in the slice starts on unlock",
			unlock:      derive.Unlock{Blocking: []derive.TicketURL{"sandbox://CC-1"}, Reason: "blocked by sandbox://CC-1"},
			slice:       map[derive.TicketURL]bool{"sandbox://CC-1": true, "sandbox://CC-2": true},
			wantLabel:   derive.OnUnlock,
			reasonNames: "sandbox://CC-1",
		},
		{
			name:        "a blocker outside the slice is refused, naming that blocker",
			unlock:      derive.Unlock{Blocking: []derive.TicketURL{"sandbox://CC-9"}, Reason: "blocked by sandbox://CC-9"},
			slice:       map[derive.TicketURL]bool{"sandbox://CC-2": true},
			wantLabel:   derive.Refused,
			reasonNames: "sandbox://CC-9",
		},
		{
			name:           "a ticket already in an active launch is refused, naming that launch",
			unlock:         noBlockers,
			slice:          map[derive.TicketURL]bool{},
			activeLaunchID: 3,
			wantLabel:      derive.Refused,
			reasonNames:    "launch 3",
		},
		{
			name:           "a row whose base already carries a conflict is refused, naming that base",
			unlock:         derive.Unlock{Unlocked: true, BaseBranch: "cc-1-first", Reason: "every blocker has a pull request"},
			slice:          map[derive.TicketURL]bool{},
			conflictedBase: "cc-1-first",
			wantLabel:      derive.Refused,
			reasonNames:    "cc-1-first",
		},
		{
			name:        "a refused blocker has no open or merged pull request",
			unlock:      derive.Unlock{Blocking: []derive.TicketURL{"sandbox://CC-9"}},
			slice:       map[derive.TicketURL]bool{},
			wantLabel:   derive.Refused,
			reasonNames: "no open or merged pull request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			label, reason := derive.LabelFor(tt.unlock, tt.slice, tt.activeLaunchID, tt.conflictedBase)
			if label != tt.wantLabel {
				t.Errorf("Preview(%+v) label = %v, want %v (reason %q)", tt.unlock, label, tt.wantLabel, reason)
			}
			if tt.reasonNames != "" && !strings.Contains(string(reason), tt.reasonNames) {
				t.Errorf("Preview(%+v) reason = %q, want it to name %q", tt.unlock, reason, tt.reasonNames)
			}
		})
	}
}
