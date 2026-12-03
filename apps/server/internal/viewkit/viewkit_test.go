package viewkit_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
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
			if got := (viewkit.ProjectMark{Name: tt.name}).Initial(); got != tt.want {
				t.Errorf("ProjectMark{Name: %q}.Initial() = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestSessionPath(t *testing.T) {
	t.Parallel()
	tests := []struct{ url, want string }{
		{"https://github.com/acme/app/issues/7", "/s/acme/app/7"},
		{"https://github.com/acme/app/issues/7/", "/s/acme/app/7"},
		{"https://github.com/acme/app/pull/7", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := viewkit.SessionPath(tt.url); got != tt.want {
			t.Errorf("SessionPath(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}
