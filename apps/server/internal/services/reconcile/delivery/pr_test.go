package delivery_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/delivery"
)

func TestDefaultPR(t *testing.T) {
	got := delivery.DefaultPR("Add thing", []delivery.Commit{{Subject: "one"}, {Subject: "two"}})
	want := delivery.PullRequest{Title: "Add thing", Body: "- one\n- two"}
	if got != want {
		t.Errorf("DefaultPR = %+v, want %+v", got, want)
	}
}

func TestParsePR(t *testing.T) {
	tests := []struct {
		name, in string
		want     delivery.PullRequest
		ok       bool
	}{
		{"title and body", "Title\n\nBody text\n", delivery.PullRequest{Title: "Title", Body: "Body text"}, true},
		{"empty body", "Title\n", delivery.PullRequest{}, false},
		{"empty", "  ", delivery.PullRequest{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := delivery.ParsePR(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Errorf("ParsePR(%q) = %+v, %v, want %+v, %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}
