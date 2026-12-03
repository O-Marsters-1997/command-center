package loop_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/runner"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

func repoByName(t *testing.T, st *storepkg.Store, name string) repos.Repo {
	t.Helper()
	all, err := reposOf(st).Repos(t.Context())
	if err != nil {
		t.Fatalf("Repos(): %v", err)
	}
	for _, repo := range all {
		if repo.Name == name {
			return repo
		}
	}
	t.Fatalf("Repos() has no %s: %+v", name, all)
	return repos.Repo{}
}

func upsertRepoAs(t *testing.T, st *storepkg.Store, name string, state derive.RepoPhase) {
	t.Helper()
	repo := repos.Repo{Name: name, Remote: "git@github.com:" + name + ".git", Phase: state, TrackedAt: testAt}
	if state == derive.RepoRefused {
		repo.RefusalKind, repo.Refusal = derive.RefusalMergeSettings, "allows merge commits"
	}
	if err := reposOf(st).UpsertRepo(t.Context(), repo); err != nil {
		t.Fatalf("UpsertRepo(%q): %v", name, err)
	}
}

func validatingLoop(t *testing.T, st *storepkg.Store, validate loop.ValidateFunc, opts ...loop.Option) *loop.Loop {
	t.Helper()
	cfg, ws := testConfigAndWorkspace(t, t.TempDir(), 1, []string{"true"})
	remoteOf := func(_ context.Context, name string) (string, error) {
		if name == "acme/missing" {
			return "", errors.New("gh: Not Found")
		}
		return "git@github.com:" + name + ".git", nil
	}
	return newLoopWithDeps(st, loop.Deps{
		Observe: noOpObserve, Clock: fixedClock(testAt), Config: cfg, Workspace: ws,
		Runner: runner.ProcessRunner{},
	}, append([]loop.Option{loop.WithValidator(validate), loop.WithRemoteOf(remoteOf)}, opts...)...)
}

func readyValidator(validations *[]string) loop.ValidateFunc {
	return func(_ context.Context, _ string, repo repos.Repo, now time.Time) (repos.Repo, error) {
		*validations = append(*validations, repo.Name)
		repo.Phase, repo.RefusalKind, repo.Refusal = derive.RepoReady, "", ""
		repo.SettingsSource, repo.SettingsReadAt = "defaults", now
		return repo, nil
	}
}

func queueTrack(t *testing.T, st *storepkg.Store, repo string) {
	t.Helper()
	if _, err := st.QueueTrackIntent(t.Context(), repo, "", testAt); err != nil {
		t.Fatalf("QueueTrackIntent(%q): %v", repo, err)
	}
}

func TestTrack(t *testing.T) {
	t.Parallel()

	t.Run("adds the repo and validates it in the same tick", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		var validations []string
		queueTrack(t, st, "acme/new")

		runOnce(t, validatingLoop(t, st, readyValidator(&validations)))

		got := repoByName(t, st, "acme/new")
		if got.Phase != derive.RepoReady || got.Remote != "git@github.com:acme/new.git" || got.SettingsSource != "defaults" {
			t.Errorf("acme/new = %+v, want ready with the remote gh gave", got)
		}
		if pending, err := st.TrackPending(t.Context(), "acme/new"); err != nil || pending {
			t.Errorf("TrackPending(acme/new) = %v, %v, want false, nil", pending, err)
		}
	})

	t.Run("hands the seed path to validation", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		var seen string
		validate := func(ctx context.Context, dataDir string, repo repos.Repo, now time.Time) (repos.Repo, error) {
			seen = repo.SeedPath
			return readyValidator(new([]string))(ctx, dataDir, repo, now)
		}
		if _, err := st.QueueTrackIntent(t.Context(), "acme/new", "/home/me/new", testAt); err != nil {
			t.Fatalf("QueueTrackIntent(acme/new): %v", err)
		}

		runOnce(t, validatingLoop(t, st, validate))

		if seen != "/home/me/new" {
			t.Errorf("validated SeedPath = %q, want /home/me/new", seen)
		}
	})

	t.Run("revalidates a refused repo and leaves a ready one alone", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		upsertRepoAs(t, st, "acme/refused", derive.RepoRefused)
		upsertRepoAs(t, st, "acme/ready", derive.RepoReady)
		var validations []string
		queueTrack(t, st, "acme/refused")
		queueTrack(t, st, "acme/ready")

		runOnce(t, validatingLoop(t, st, readyValidator(&validations)))

		if diff := cmp.Diff([]string{"acme/refused"}, validations); diff != "" {
			t.Errorf("validated repos mismatch (-want +got):\n%s", diff)
		}
		if got := repoByName(t, st, "acme/refused"); got.Phase != derive.RepoReady || got.RefusalKind != "" {
			t.Errorf("acme/refused = %+v, want ready with the refusal cleared", got)
		}
	})

	t.Run("refuses a repo GitHub does not know without validating it", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		var validations []string
		queueTrack(t, st, "acme/missing")

		runOnce(t, validatingLoop(t, st, readyValidator(&validations)))

		got := repoByName(t, st, "acme/missing")
		if got.Phase != derive.RepoRefused || got.RefusalKind != derive.RefusalClone || len(validations) != 0 {
			t.Errorf("acme/missing = %+v (validated %v), want refused(clone) and never validated", got, validations)
		}
	})

	t.Run("the first tick settles each cloning repo into ready or refused", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		upsertRepoAs(t, st, "acme/good", derive.RepoCloning)
		upsertRepoAs(t, st, "acme/merges", derive.RepoCloning)
		validate := func(_ context.Context, _ string, repo repos.Repo, now time.Time) (repos.Repo, error) {
			if repo.Name == "acme/merges" {
				repo.Phase, repo.RefusalKind, repo.Refusal = derive.RepoRefused, derive.RefusalMergeSettings, "allows merge commits"
				return repo, nil
			}
			repo.Phase, repo.SettingsSource, repo.SettingsReadAt = derive.RepoReady, "defaults", now
			return repo, nil
		}

		runOnce(t, validatingLoop(t, st, validate))

		if good := repoByName(t, st, "acme/good"); good.Phase != derive.RepoReady || !good.SettingsReadAt.Equal(testAt) {
			t.Errorf("acme/good = %+v, want ready with its settings read at %v", good, testAt)
		}
		if merges := repoByName(t, st, "acme/merges"); merges.Phase != derive.RepoRefused ||
			merges.RefusalKind != derive.RefusalMergeSettings {
			t.Errorf("acme/merges = %+v, want refused(merge_settings)", merges)
		}
		lastErr, err := st.LastError(t.Context())
		if err != nil || lastErr.IsNone() || !strings.Contains(lastErr.Unwrap().Message, "acme/merges") {
			t.Errorf("LastError() = %v, %v, want one naming acme/merges", lastErr, err)
		}
	})

	t.Run("a validator that cannot answer leaves its repo cloning and the others settle", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		upsertRepoAs(t, st, "acme/offline", derive.RepoCloning)
		upsertRepoAs(t, st, "acme/good", derive.RepoCloning)
		validate := func(_ context.Context, _ string, repo repos.Repo, _ time.Time) (repos.Repo, error) {
			if repo.Name == "acme/offline" {
				return repo, os.ErrDeadlineExceeded
			}
			repo.Phase = derive.RepoReady
			return repo, nil
		}

		runOnce(t, validatingLoop(t, st, validate))

		got := [2]derive.RepoPhase{repoByName(t, st, "acme/offline").Phase, repoByName(t, st, "acme/good").Phase}
		if want := [2]derive.RepoPhase{derive.RepoCloning, derive.RepoReady}; got != want {
			t.Errorf("phases of acme/offline, acme/good = %v, want %v", got, want)
		}
	})

	t.Run("a repo refused for other than settings_parse waits for Track even with clean settings", func(t *testing.T) {
		t.Parallel()
		root, _ := repoWithOrigin(t)
		cfg, ws := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		upsertRepoAs(t, st, "repo", derive.RepoRefused)
		forge := &ghtest.Forge{}
		observe := loop.NewObserver(reconcileOf(st), reposOf(st), forge, cfg)
		runOnce(t, newLoop(st, observe, fixedClock(testAt), cfg, ws, runner.ProcessRunner{}, loop.WithForge(forge)))

		if got := repoByName(t, st,
			"repo"); got.Phase != derive.RepoRefused || got.RefusalKind != derive.RefusalMergeSettings {
			t.Errorf("repo = %+v, want still refused(merge_settings)", got)
		}
	})

	t.Run("breaking the settings file refuses the repo within a tick and fixing it heals", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		cfg, ws := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		trackRepo(t, st, "repo", root+"/remote.git")
		ticket := sandboxTicket("1")
		if err := st.UpsertTickets(t.Context(), []storepkg.Ticket{ticket}); err != nil {
			t.Fatalf("UpsertTickets: %v", err)
		}
		forge := &ghtest.Forge{}
		observe := loop.NewObserver(reconcileOf(st), reposOf(st), forge, cfg)
		lp := newLoop(st, observe, fixedClock(testAt), cfg, ws, runner.ProcessRunner{},
			loop.WithForge(forge))
		tick := func() repos.Repo {
			t.Helper()
			runOnce(t, lp)
			return repoByName(t, st, "repo")
		}

		if got := tick(); got.Phase != derive.RepoReady || got.SettingsSource != string(config.SourceDefaults) {
			t.Fatalf("repo after a clean tick = %+v, want ready from defaults", got)
		}
		pushSettingsFile(t, repoPath, "stackin = true\n")
		if got := tick(); got.Phase != derive.RepoRefused || got.RefusalKind != derive.RefusalSettingsParse {
			t.Fatalf("repo after the file broke = %+v, want refused(settings_parse)", got)
		}
		if tickets, err := st.Tickets(t.Context()); err != nil || len(tickets) != 1 {
			t.Fatalf("Tickets() = %+v, %v, want the refused repo's ticket kept", tickets, err)
		}
		pushSettingsFile(t, repoPath, "stacking = true\n")
		if healed := tick(); healed.Phase != derive.RepoReady || healed.Refusal != "" ||
			healed.SettingsSource != string(config.SourceFile) {
			t.Errorf("repo after the fix = %+v, want ready from origin/main's file", healed)
		}
	})
}
