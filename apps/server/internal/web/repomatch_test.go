package web_test

import (
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestRepoMatch(t *testing.T) {
	server := reposServer(t, &atomic.Int32{})
	tracked := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", alphaRepo.Remote}} {
		git := exec.CommandContext(t.Context(), "git", append([]string{"-C", tracked}, args...)...)
		if out, err := git.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}

	tests := []struct {
		name     string
		dir      string
		wantRepo string
		wantPath string
	}{
		{"tracked checkout", tracked, "acme/alpha", "/repos/acme/alpha"},
		{"outside any repo", t.TempDir(), "", "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apiGet[view.RepoMatch](t, server, "/api/repos/match?dir="+url.QueryEscape(tt.dir))
			if got.Repo != tt.wantRepo || !strings.HasSuffix(got.URL, tt.wantPath) {
				t.Errorf("match = %+v, want repo %q and url ending %q", got, tt.wantRepo, tt.wantPath)
			}
		})
	}

	rec := do(t, server, http.MethodGet, "/api/repos/match?dir=relative", req{})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("relative dir = %d, want 400", rec.Code)
	}
}
