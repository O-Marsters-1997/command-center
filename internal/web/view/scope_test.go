package view_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/internal/web/view"
)

func TestProjectMark_Initial(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		want string
	}{
		{name: "", want: ""},
		{name: "alpha", want: "A"},
		{name: "émile", want: "É"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := (view.ProjectMark{Name: tt.name}).Initial(); got != tt.want {
				t.Errorf("ProjectMark{Name: %q}.Initial() = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}
