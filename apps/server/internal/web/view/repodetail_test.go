package view_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/viewkit"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestReader_RepoPage_Worktrees(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	st := cctest.Store(t)
	reconciletest.Tickets(t, st,
		store.Ticket{URL: "https://github.com/acme/web/issues/1", Repo: "acme/web", Branch: "cc-1", Feature: "alpha"},
	)
	spender := usage.New(cctest.Pool(st), nil)
	reposModule := repos.New(cctest.Pool(st), nil, nil, nil, nil)
	if err := reposModule.UpsertRepo(ctx, repos.Repo{
		Name: "acme/web", Phase: derive.RepoReady, TrackedAt: testNow,
	}); err != nil {
		t.Fatalf("UpsertRepo: %v", err)
	}
	rec := reconcile.New(st, spender, config.Config{}, reconciletest.BuiltinSource())
	obs := derive.NewObservation(testNow)
	obs.Worktrees[derive.BranchRef{Repo: "acme/web", Branch: "cc-1"}] = "/wt/web-cc-1"
	obs.Worktrees[derive.BranchRef{Repo: "acme/web", Branch: "orphan"}] = "/wt/web-orphan"
	obs.Worktrees[derive.BranchRef{Repo: "acme/api", Branch: "cc-9"}] = "/wt/api-cc-9"
	obs.Settings["acme/web"] = derive.RepoSettings{Stacking: true, Protect: []string{"infra/**"}}
	frame, err := rec.Frame(ctx, testNow, obs, derive.Observation{})
	if err != nil {
		t.Fatalf("Frame: %v", err)
	}
	board := published.New(stream.Discard{})
	if err := board.Publish(ctx, frame); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	reader := view.NewReader(rec, claude.Logs{}, board, spender, nil, reposModule, "", view.ReaderSettings{})
	disk := published.NewDiskReadings()
	disk.Set("/wt/web-cc-1", published.DiskReading{Bytes: 3 << 20, At: testNow.Add(-time.Minute)})
	reader.UseDisk(disk)

	page, err := reader.RepoPage(ctx, testNow, "acme/web", nil)
	if err != nil {
		t.Fatalf("RepoPage(acme/web) error = %v", err)
	}

	gotRows := make([][3]string, len(page.Worktrees))
	for i, wt := range page.Worktrees {
		gotRows[i] = [3]string{wt.Path, wt.Size, wt.Session}
	}
	wantRows := [][3]string{{"/wt/web-cc-1", "3.0 MiB", "#1"}, {"/wt/web-orphan", "—", ""}}
	if diff := cmp.Diff(wantRows, gotRows); diff != "" {
		t.Errorf("worktrees path, size, session (-want +got):\n%s", diff)
	}
	wantKPIs := []viewkit.Figure{
		{Label: "Worktrees", Value: "2"}, {Label: "Disk", Value: "3.0 MiB"}, {Label: "Last sync", Value: "never"},
	}
	if diff := cmp.Diff(wantKPIs, page.KPIs); diff != "" {
		t.Errorf("KPIs (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"infra/**"}, page.Protected); diff != "" {
		t.Errorf("protected paths (-want +got):\n%s", diff)
	}
}
