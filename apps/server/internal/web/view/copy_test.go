package view

import "testing"

func TestBoardCopy(t *testing.T) {
	tests := []struct {
		name       string
		open       int
		features   int
		tickets    int
		repoScoped bool
		wantSub    string
		wantEmpty  string
	}{
		{"one feature", 2, 1, 2, false, "2 open across 1 feature", "No tickets match this view."},
		{"many features", 5, 3, 5, false, "5 open across 3 features", "No tickets match this view."},
		{"empty repo", 0, 0, 0, true, "0 open across 0 features", "No tickets in this repo yet"},
		{"empty unscoped", 0, 0, 0, false, "0 open across 0 features", "No tickets match this view."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := boardCopy(tt.open, tt.features, tt.tickets, tt.repoScoped)
			if got.Subtitle != tt.wantSub || got.EmptyText != tt.wantEmpty {
				t.Errorf("boardCopy() = %q, %q, want %q, %q", got.Subtitle, got.EmptyText, tt.wantSub, tt.wantEmpty)
			}
		})
	}
}

func TestSessionCopy(t *testing.T) {
	tests := []struct {
		name            string
		running         bool
		awaiting        bool
		wantPlaceholder string
		wantLabel       string
		wantSend        string
	}{
		{"idle", false, false, "Reply or add a follow-up", "follow-up prompt", "Send"},
		{"running", true, false, "Queue a follow-up for when this run ends", "follow-up prompt", "Send"},
		{"awaiting", false, true, "Reply or add a follow-up", "reply", "Reply"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sessionCopy(tt.running, tt.awaiting)
			if got.ComposerPlaceholder != tt.wantPlaceholder ||
				got.ComposerLabel != tt.wantLabel ||
				got.SendLabel != tt.wantSend ||
				got.PendingNote == "" {
				t.Errorf("sessionCopy(%v, %v) = %+v", tt.running, tt.awaiting, got)
			}
		})
	}
}
