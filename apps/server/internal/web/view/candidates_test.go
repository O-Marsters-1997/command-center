package view_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestCanLaunch(t *testing.T) {
	t.Parallel()
	ready, refused := view.Candidate{Launchable: true}, view.Candidate{}
	tests := []struct {
		name  string
		modal view.LaunchModal
		want  bool
	}{
		{"a launchable candidate", view.LaunchModal{Candidates: []view.Candidate{refused, ready}}, true},
		{"only refused candidates", view.LaunchModal{Candidates: []view.Candidate{refused}}, false},
		{"an import is pending", view.LaunchModal{Pending: true, Candidates: []view.Candidate{ready}}, false},
		{"the import was refused", view.LaunchModal{Refused: "bad", Candidates: []view.Candidate{ready}}, false},
		{"no candidates", view.LaunchModal{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := view.CanLaunch(tt.modal); got != tt.want {
				t.Errorf("CanLaunch() = %v, want %v", got, tt.want)
			}
		})
	}
}
