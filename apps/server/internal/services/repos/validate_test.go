package repos_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

func TestMain(m *testing.M) { os.Exit(gittest.RunMain(m)) }

var validatedAt = time.Date(2026, 10, 8, 9, 0, 0, 0, time.UTC)

const squashOnlyMain = `{"allow_merge_commit":false,"allow_rebase_merge":false,"default_branch":"main"}`

func pathWithFakeGh(t *testing.T, apiJSON string) {
	t.Helper()
	bin := t.TempDir()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("LookPath(git): %v", err)
	}
	if err := os.Symlink(git, filepath.Join(bin, "git")); err != nil {
		t.Fatalf("Symlink(git): %v", err)
	}
	script := "#!/bin/sh\nprintf '%s' '" + apiJSON + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatalf("WriteFile(gh): %v", err)
	}
	t.Setenv("PATH", bin)
}

func TestValidate(t *testing.T) {
	t.Run("refuses a master default before cloning it", func(t *testing.T) {
		pathWithFakeGh(t, `{"allow_merge_commit":false,"allow_rebase_merge":false,"default_branch":"master"}`)
		dataDir := t.TempDir()
		repo := repos.Repo{Name: "acme/old", Remote: "/nowhere/remote.git", Phase: derive.RepoCloning}

		got, err := repos.Validate(t.Context(), dataDir, repo, validatedAt)
		if err != nil {
			t.Fatalf("Validate() error = %v", err)
		}
		if got.Phase != derive.RepoRefused || got.RefusalKind != derive.RefusalDefaultBranch ||
			got.DefaultBranch != "master" {
			t.Errorf("Validate(acme/old) = %+v, want refused(default_branch) on master", got)
		}
		if _, err := os.Stat(config.CheckoutPath(dataDir, repo.Name)); !os.IsNotExist(err) {
			t.Errorf("Stat(checkout) error = %v, want it never cloned", err)
		}
	})

	t.Run("clones an accepted repo and reads its settings", func(t *testing.T) {
		_, origin := gittest.WithOrigin(t)
		pathWithFakeGh(t, squashOnlyMain)
		dataDir := t.TempDir()
		repo := repos.Repo{Name: "acme/cc", Remote: origin, Phase: derive.RepoCloning}

		got, err := repos.Validate(t.Context(), dataDir, repo, validatedAt)
		if err != nil {
			t.Fatalf("Validate() error = %v", err)
		}
		if got.Phase != derive.RepoReady || got.SettingsSource != string(config.SourceDefaults) ||
			!got.SettingsReadAt.Equal(validatedAt) || got.DefaultBranch != "main" {
			t.Errorf("Validate(acme/cc) = %+v, want ready on main from defaults at %v", got, validatedAt)
		}
		if _, err := os.Stat(filepath.Join(config.CheckoutPath(dataDir, repo.Name), "README.md")); err != nil {
			t.Errorf("Stat(cloned README) error = %v", err)
		}
	})

	t.Run("refuses a repo whose settings file does not parse", func(t *testing.T) {
		checkout, origin := gittest.WithOrigin(t)
		gittest.Commit(t, checkout, config.SettingsFile, "stackin = true\n")
		gittest.Run(t, checkout, "push", "-q", "origin", "main")
		pathWithFakeGh(t, squashOnlyMain)
		repo := repos.Repo{Name: "acme/cc", Remote: origin, Phase: derive.RepoCloning}

		got, err := repos.Validate(t.Context(), t.TempDir(), repo, validatedAt)
		if err != nil {
			t.Fatalf("Validate() error = %v", err)
		}
		if got.Phase != derive.RepoRefused || got.RefusalKind != derive.RefusalSettingsParse {
			t.Errorf("Validate(acme/cc) = %+v, want refused(settings_parse)", got)
		}
	})
}

func TestReadSettings(t *testing.T) {
	t.Parallel()

	t.Run("reads origin/main, never a branch or the working tree", func(t *testing.T) {
		t.Parallel()
		checkout, _ := gittest.WithOrigin(t)
		gittest.Commit(t, checkout, config.SettingsFile, "deny = [\"go.mod\"]\n")
		gittest.Run(t, checkout, "push", "-q", "origin", "main")
		gittest.Run(t, checkout, "switch", "-q", "-c", "ticket")
		path := filepath.Join(checkout, config.SettingsFile)
		if err := os.WriteFile(path, []byte("deny = []\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(%s): %v", path, err)
		}
		gittest.Run(t, checkout, "commit", "-q", "-am", "loosen")

		got, source, err := repos.ReadSettings(t.Context(), checkout)
		if err != nil {
			t.Fatalf("ReadSettings() error = %v", err)
		}
		want := derive.RepoSettings{Tracker: "github", Deny: []string{"go.mod"}}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("ReadSettings() mismatch (-want +got):\n%s", diff)
		}
		if source != config.SourceFile {
			t.Errorf("ReadSettings() source = %q, want %q", source, config.SourceFile)
		}
	})
}
