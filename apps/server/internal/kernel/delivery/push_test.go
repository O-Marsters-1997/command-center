package delivery_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/delivery"
)

func TestClassify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		paths      []string
		policy     delivery.Policy
		want       []delivery.PathMatch
		wantPushed bool
	}{
		{
			name: "workflow file is protected by default", paths: []string{".github/workflows/x.yaml"},
			want: []delivery.PathMatch{{Path: ".github/workflows/x.yaml", Rule: ".github/**",
				Tier: delivery.TierProtected}},
			wantPushed: true,
		},
		{
			name: "protect list naming a default changes nothing", paths: []string{".github/workflows/x.yaml"},
			policy: delivery.Policy{Protect: []string{".github/**"}},
			want: []delivery.PathMatch{{Path: ".github/workflows/x.yaml", Rule: ".github/**",
				Tier: delivery.TierProtected}},
			wantPushed: true,
		},
		{
			name: "mergify config is denied", paths: []string{".mergify.yml"},
			want: []delivery.PathMatch{{Path: ".mergify.yml", Rule: ".mergify.yml", Tier: delivery.TierDenied}},
		},
		{
			name: "env file is denied", paths: []string{".env.local"},
			want: []delivery.PathMatch{{Path: ".env.local", Rule: ".env*", Tier: delivery.TierDenied}},
		},
		{
			name: "protect moves a default deny to protected", paths: []string{".npmrc"},
			policy:     delivery.Policy{Protect: []string{".npmrc"}},
			want:       []delivery.PathMatch{{Path: ".npmrc", Rule: ".npmrc", Tier: delivery.TierProtected}},
			wantPushed: true,
		},
		{
			name: "the settings file stays denied whatever protect says", paths: []string{delivery.SettingsFile},
			policy: delivery.Policy{Protect: []string{delivery.SettingsFile}},
			want:   []delivery.PathMatch{{Path: delivery.SettingsFile, Rule: delivery.SettingsFile, Tier: delivery.TierDenied}},
		},
		{
			name: "a path in both lists is denied", paths: []string{"packages/foo/package.json"},
			policy: delivery.Policy{Deny: []string{"packages/foo/package.json"}},
			want: []delivery.PathMatch{
				{Path: "packages/foo/package.json", Rule: "packages/foo/package.json", Tier: delivery.TierDenied},
			},
		},
		{
			name: "matches keep input order", paths: []string{"a.go", "bun.lock", ".npmrc", "CODEOWNERS"},
			want: []delivery.PathMatch{
				{Path: "bun.lock", Rule: "**/bun.lock", Tier: delivery.TierProtected},
				{Path: ".npmrc", Rule: ".npmrc", Tier: delivery.TierDenied},
				{Path: "CODEOWNERS", Rule: "CODEOWNERS", Tier: delivery.TierProtected},
			},
		},
		{name: "application-only diff matches nothing", paths: []string{"internal/app/handler.go"}, wantPushed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := delivery.Classify(tt.paths, tt.policy)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Classify(%q) mismatch (-want +got):\n%s", tt.paths, diff)
			}
			if pushed := len(delivery.Denied(got)) == 0; pushed != tt.wantPushed {
				t.Errorf("Classify(%q) pushes = %t, want %t", tt.paths, pushed, tt.wantPushed)
			}
			if n := len(delivery.Denied(got)) + len(delivery.Protected(got)); n != len(got) {
				t.Errorf("Denied + Protected of %v = %d matches, want %d", got, n, len(got))
			}
		})
	}
}

func TestCheckPattern(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern string
		wantOK  bool
	}{
		{pattern: "go.mod", wantOK: true},
		{pattern: "secrets/**", wantOK: true},
		{pattern: "**/id_rsa", wantOK: true},
		{pattern: ".env*", wantOK: true},
		{pattern: "", wantOK: false},
		{pattern: "*.pem", wantOK: false},
		{pattern: "**/*.pem", wantOK: false},
		{pattern: "config/secret*", wantOK: false},
		{pattern: "**/keys/id_rsa", wantOK: false},
		{pattern: "src/**/secret", wantOK: false},
		{pattern: "/**", wantOK: false},
		{pattern: "key?.txt", wantOK: false},
		{pattern: "[ab].txt", wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			t.Parallel()
			if err := delivery.CheckPattern(tt.pattern); (err == nil) != tt.wantOK {
				t.Errorf("CheckPattern(%q) = %v, want ok %v", tt.pattern, err, tt.wantOK)
			}
		})
	}
}

func TestProtectedSection(t *testing.T) {
	t.Parallel()

	if got := delivery.ProtectedSection(nil); got != "" {
		t.Errorf("ProtectedSection(nil) = %q, want empty", got)
	}
	got := delivery.ProtectedSection([]delivery.PathMatch{
		{Path: ".github/workflows/ci.yaml", Rule: ".github/**", Added: 3, Deleted: 1},
	})
	want := "## Protected paths\n\n- `.github/workflows/ci.yaml` (rule `.github/**`) +3 −1"
	if got != want {
		t.Errorf("ProtectedSection() = %q, want %q", got, want)
	}
}

func TestPRBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		base   string
		number int
		want   string
	}{
		{name: "a root PR never carries the stacking line", base: "main", number: 42, want: ""},
		{name: "no blocker PR number to reference", base: "feat-parent", number: 0, want: ""},
		{name: "a stacked PR names its blocker", base: "feat-parent", number: 42, want: "Merge after #42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := delivery.PRBody(tt.base, tt.number); got != tt.want {
				t.Errorf("PRBody(%q, %d) = %q, want %q", tt.base, tt.number, got, tt.want)
			}
		})
	}
}
