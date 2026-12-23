package config_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/verdict"
)

func TestReadRepoSettings(t *testing.T) {
	t.Parallel()

	type result struct {
		Settings derive.RepoSettings
		Source   config.Source
	}

	t.Run("a missing file answers defaults", func(t *testing.T) {
		t.Parallel()
		settings, source, err := config.ReadRepoSettings(nil, false)
		if err != nil {
			t.Fatalf("ReadRepoSettings() error = %v", err)
		}
		want := result{Settings: derive.RepoSettings{Tracker: "github"}, Source: config.SourceDefaults}
		if diff := cmp.Diff(want, result{settings, source}); diff != "" {
			t.Errorf("ReadRepoSettings() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("decodes every key", func(t *testing.T) {
		t.Parallel()
		body := `
tracker        = "linear"
stacking       = true
compat_check   = "compat"
mergify_sha    = "sha256:1"
deny           = ["go.mod"]
mcp            = ["twenty", "codegraph"]
verify_command = ["go", "vet"]
raise          = "manual"

[insights]
stages        = ["grill", "tdd"]
rollup_checks = ["gate", "*-all"]

[checks]
all_of = [{ success = "Lint" }, { any_of = [{ success = "A" }, { author = "bot" }] }]
`
		settings, source, err := config.ReadRepoSettings([]byte(body), true)
		if err != nil {
			t.Fatalf("ReadRepoSettings() error = %v", err)
		}
		want := result{
			Settings: derive.RepoSettings{
				Tracker: "linear", Stacking: true, CompatCheck: "compat", MergifySHA: "sha256:1",
				Deny: []string{"go.mod"}, MCP: []string{"twenty", "codegraph"}, VerifyCommand: []string{"go", "vet"},
				Raise: derive.RaiseManual,
				Insights: derive.InsightsSettings{
					RetiredStages: []string{"grill", "tdd"}, RollupChecks: []string{"gate", "*-all"},
				},
				Checks: verdict.Predicate{AllOf: []verdict.Predicate{
					{Success: "Lint"},
					{AnyOf: []verdict.Predicate{{Success: "A"}, {Author: "bot"}}},
				}},
			},
			Source: config.SourceFile,
		}
		if diff := cmp.Diff(want, result{settings, source}); diff != "" {
			t.Errorf("ReadRepoSettings() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("errors name the line", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name, body string
			wantLine   int
		}{
			{"parse error", "stacking = true\ndeny = [\n", 2},
			{"unknown key", "stacking = true\nstackin = true\n", 2},
			{"unknown insights key", "[insights]\nrollup_checks = [\"a\"]\nrollup = [\"b\"]\n", 3},
			{"invalid raise", "stacking = true\nraise = \"sometimes\"\n", 2},
			{"invalid predicate", "stacking = true\n[checks]\nsuccess = \"a\"\nskipped = \"b\"\n", 2},
			{"unsupported deny pattern", "stacking = true\ndeny = [\"go.mod\", \"*.pem\"]\n", 2},
			{"unsupported protect pattern", "stacking = true\nprotect = [\"src/**/gen\"]\n", 2},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				_, _, err := config.ReadRepoSettings([]byte(tt.body), true)
				parseErr, ok := errors.AsType[*config.SettingsParseError](err)
				if !ok || parseErr.Line != tt.wantLine {
					t.Errorf("ReadRepoSettings(%q) error = %v, want a parse error on line %d", tt.body, err, tt.wantLine)
				}
			})
		}
	})
}
