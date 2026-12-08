package loop_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

func queueRepoRefresh(t *testing.T, st *storepkg.Store, repo string) {
	t.Helper()
	if _, err := st.QueueRepoRefresh(t.Context(), repo, testAt); err != nil {
		t.Fatalf("QueueRepoRefresh(%q): %v", repo, err)
	}
}

func TestRepoRefresh(t *testing.T) {
	t.Parallel()

	t.Run("revalidates a ready and a refused repo in the same tick", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		upsertRepoAs(t, st, "acme/ready", derive.RepoReady)
		upsertRepoAs(t, st, "acme/refused", derive.RepoRefused)
		var validations []string
		queueRepoRefresh(t, st, "acme/ready")
		queueRepoRefresh(t, st, "acme/refused")

		runOnce(t, validatingLoop(t, st, readyValidator(&validations)))

		if diff := cmp.Diff([]string{"acme/ready", "acme/refused"}, validations); diff != "" {
			t.Errorf("validated repos mismatch (-want +got):\n%s", diff)
		}
		for _, name := range []string{"acme/ready", "acme/refused"} {
			if got := repoByName(t, st, name); got.Phase != derive.RepoReady || !got.SettingsReadAt.Equal(testAt) {
				t.Errorf("%s = %+v, want ready with its settings read at %v", name, got, testAt)
			}
		}
		if pending, err := st.PendingIntents(t.Context(), derive.VerbRefreshRepo); err != nil || len(pending) != 0 {
			t.Errorf("pending refresh-repo intents = %+v (err %v), want none", pending, err)
		}
	})

	t.Run("keeps the repo's phase when the check cannot reach github", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		upsertRepoAs(t, st, "acme/ready", derive.RepoReady)
		queueRepoRefresh(t, st, "acme/ready")
		unreachable := func(_ context.Context, _ string, repo repos.Repo, _ time.Time) (repos.Repo, error) {
			return repo, errors.New("gh: connection refused")
		}

		runOnce(t, validatingLoop(t, st, unreachable))

		if got := repoByName(t, st, "acme/ready"); got.Phase != derive.RepoReady {
			t.Errorf("phase = %q, want %q", got.Phase, derive.RepoReady)
		}
		if pending, err := st.PendingIntents(t.Context(), derive.VerbRefreshRepo); err != nil || len(pending) != 0 {
			t.Errorf("pending refresh-repo intents = %+v (err %v), want none", pending, err)
		}
	})

	t.Run("consumes a refresh of a repo that is not tracked without tracking it", func(t *testing.T) {
		t.Parallel()
		st := openStore(t)
		var validations []string
		queueRepoRefresh(t, st, "acme/gone")

		runOnce(t, validatingLoop(t, st, readyValidator(&validations)))

		if pending, err := st.PendingIntents(t.Context(), derive.VerbRefreshRepo); err != nil || len(pending) != 0 {
			t.Errorf("pending refresh-repo intents = %+v (err %v), want none", pending, err)
		}
		tracked, err := reposOf(st).Repos(t.Context())
		if err != nil || len(tracked) != 0 || len(validations) != 0 {
			t.Errorf("repos = %+v, validated %v (err %v), want neither", tracked, validations, err)
		}
	})
}
