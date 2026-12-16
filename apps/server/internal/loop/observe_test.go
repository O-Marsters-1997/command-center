package loop_test

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
)

type observerFixture struct {
	repoPath string
	store    *storepkg.Store
	observe  observeFn
}

func newObserverFixture(t *testing.T) *observerFixture {
	t.Helper()
	root, repoPath := repoWithOrigin(t)
	cfg, _ := testConfigAndWorkspace(t, root, 1, []string{"true"})
	store := openStore(t)
	trackRepo(t, store, "repo", filepath.Join(root, "remote.git"))
	observe := observer(store, &ghtest.Forge{}, cfg)
	return &observerFixture{repoPath: repoPath, store: store, observe: observe}
}

func (f *observerFixture) observation(t *testing.T) derive.Observation {
	t.Helper()
	obs, err := f.observe(t.Context())
	if err != nil {
		t.Fatalf("observe() error = %v", err)
	}
	return obs
}

func (f *observerFixture) pushBranch(t *testing.T, branch, file, body string) {
	t.Helper()
	gittest.Run(t, f.repoPath, "switch", "-q", "-C", branch, "origin/main")
	gittest.Commit(t, f.repoPath, file, body)
	gittest.Run(t, f.repoPath, "push", "-q", "-f", "origin", branch)
	gittest.Run(t, f.repoPath, "switch", "-q", "main")
}

func TestNewObserver(t *testing.T) {
	t.Parallel()

	t.Run("reads settings from origin/main each tick and never from a branch", func(t *testing.T) {
		t.Parallel()
		f := newObserverFixture(t)
		deny := func() []string { return f.observation(t).Settings["repo"].Deny }

		if got := deny(); len(got) != 0 {
			t.Fatalf("Settings[repo].Deny with no settings file = %v, want none", got)
		}
		pushSettingsFile(t, f.repoPath, "deny = [\"go.mod\"]\n")
		if diff := cmp.Diff([]string{"go.mod"}, deny()); diff != "" {
			t.Errorf("Settings[repo].Deny after main changed mismatch (-want +got):\n%s", diff)
		}
		gittest.Run(t, f.repoPath, "switch", "-q", "-c", "ticket")
		pushSettingsFile(t, f.repoPath, "deny = []\n")
		gittest.Run(t, f.repoPath, "push", "-q", "origin", "ticket")
		if diff := cmp.Diff([]string{"go.mod"}, deny()); diff != "" {
			t.Errorf("Settings[repo].Deny after a branch changed mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("logs one timing line per repo with every observe phase", func(t *testing.T) {
		t.Parallel()
		root, _ := repoWithOrigin(t)
		cfg, _ := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		trackRepo(t, st, "repo", filepath.Join(root, "remote.git"))
		var buf bytes.Buffer
		observe := loop.NewObserver(reposOf(st), &ghtest.Forge{}, cfg, slog.New(slog.NewTextHandler(&buf, nil)))
		in, err := reconcile.New(st, noSpend{}, cfg, reconciletest.BuiltinSource()).Load(t.Context())
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if _, err := observe(t.Context(), in); err != nil {
			t.Fatalf("observe() error = %v", err)
		}
		got := buf.String()
		if n := strings.Count(got, `msg="observe timing"`); n != 1 {
			t.Fatalf("observe timing lines = %d, want 1; log:\n%s", n, got)
		}
		for _, field := range []string{"repo=repo", "fetch=", "settings=", "pull_requests=", "tips=", "worktrees="} {
			if !strings.Contains(got, field) {
				t.Errorf("observe timing line lacks %q; log:\n%s", field, got)
			}
		}
	})

	t.Run("marks a tracked issue absent from the open list as closed", func(t *testing.T) {
		t.Parallel()
		root, _ := repoWithOrigin(t)
		cfg, _ := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		trackRepo(t, st, "repo", filepath.Join(root, "remote.git"))
		open := derive.TicketURL("https://github.com/o/repo/issues/1")
		closed := derive.TicketURL("https://github.com/o/repo/issues/2")
		offTracker := derive.TicketURL("sandbox://PLA-3")
		if err := st.UpsertTickets(t.Context(), []storepkg.Ticket{
			{URL: string(open), Repo: "repo", Branch: "cc-1"},
			{URL: string(closed), Repo: "repo", Branch: "cc-2"},
			{URL: string(offTracker), Repo: "repo", Branch: "cc-3"},
		}); err != nil {
			t.Fatalf("UpsertTickets: %v", err)
		}
		forge := &ghtest.Forge{}
		forge.Seed(ghtest.Seed{Titles: map[string]string{string(open): "Open one"}})

		obs, err := observer(st, forge, cfg)(t.Context())
		if err != nil {
			t.Fatalf("observe() error = %v", err)
		}
		if diff := cmp.Diff(map[derive.TicketURL]bool{closed: true}, obs.ClosedIssues); diff != "" {
			t.Errorf("ClosedIssues mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("an mcp server in neither .mcp.json nor ~/.claude.json is a settings error", func(t *testing.T) {
		t.Parallel()
		f := newObserverFixture(t)
		pushSettingsFile(t, f.repoPath, "mcp = [\"ghost\"]\n")
		obs := f.observation(t)
		if got := obs.SettingsErrors["repo"]; !strings.Contains(got, "ghost") {
			t.Errorf("SettingsErrors[repo] = %q, want it to name ghost", got)
		}
	})

	t.Run("hashes .mergify.yml at origin/main, not the working tree", func(t *testing.T) {
		t.Parallel()
		f := newObserverFixture(t)
		gittest.Commit(t, f.repoPath, ".mergify.yml", "pull_request_rules: []\n")
		pushSettingsFile(t, f.repoPath, "mergify_sha = \"pinned\"\n")
		clean := f.observation(t).MergifyHash["repo"]
		if clean == "" {
			t.Fatal("MergifyHash[repo] = \"\", want a hash")
		}

		mergify := filepath.Join(f.repoPath, ".mergify.yml")
		if err := os.WriteFile(mergify, []byte("pull_request_rules: [tampered]\n"), 0o600); err != nil {
			t.Fatalf("WriteFile(%q): %v", mergify, err)
		}
		if got := f.observation(t).MergifyHash["repo"]; got != clean {
			t.Errorf("MergifyHash[repo] with a dirty working tree = %q, want %q", got, clean)
		}

		gittest.Run(t, f.repoPath, "checkout", "-q", "--", ".mergify.yml")
		gittest.Run(t, f.repoPath, "checkout", "-q", "-b", "elsewhere")
		gittest.Run(t, f.repoPath, "rm", "-q", ".mergify.yml")
		gittest.Run(t, f.repoPath, "commit", "-q", "-m", "drop mergify config on another branch")
		if got := f.observation(t).MergifyHash["repo"]; got != clean {
			t.Errorf("MergifyHash[repo] on another branch = %q, want %q", got, clean)
		}
	})

	t.Run("one repo's fetch failure carries its last observation and leaves the others observed", func(t *testing.T) {
		t.Parallel()
		root, _ := repoWithOrigin(t)
		if err := os.MkdirAll(config.CheckoutPath(root, "acme/broken"), 0o700); err != nil {
			t.Fatalf("MkdirAll(acme/broken): %v", err)
		}
		cfg, _ := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		trackRepo(t, st, "repo", root+"/remote.git")
		upsertRepoAs(t, st, "acme/broken", derive.RepoReady)
		brokenPR := branchRef("acme/broken", "cc-1")
		previous := derive.Observation{PRs: map[derive.BranchRef]derive.PR{brokenPR: {Number: 7, State: derive.Open}}}
		if err := st.SaveObservation(t.Context(), previous); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}

		obs, err := observer(st, &ghtest.Forge{}, cfg)(t.Context())
		if err != nil {
			t.Fatalf("observe() error = %v", err)
		}
		if obs.PRs[brokenPR].Number != 7 {
			t.Errorf("PRs[%v].Number = %d, want 7 carried forward", brokenPR, obs.PRs[brokenPR].Number)
		}
		if _, ok := obs.Settings["repo"]; !ok {
			t.Errorf("Settings has no repo, want it observed despite acme/broken failing")
		}
		if len(obs.RepoErrors) != 1 || obs.RepoErrors["acme/broken"] == "" {
			t.Errorf("RepoErrors = %+v, want exactly acme/broken", obs.RepoErrors)
		}
	})

	t.Run("marks an open PR head that descends from the last pushed tip", func(t *testing.T) {
		t.Parallel()
		root, repoPath := repoWithOrigin(t)
		cfg, _ := testConfigAndWorkspace(t, root, 1, []string{"true"})
		st := openStore(t)
		trackRepo(t, st, "repo", filepath.Join(root, "remote.git"))
		reconciletest.Tickets(t, st, storepkg.Ticket{URL: "sandbox://A", Repo: "repo", Branch: "a"})
		forge := &ghtest.Forge{}
		observe := observer(st, forge, cfg)
		f := &observerFixture{repoPath: repoPath, store: st, observe: observe}
		a := branchRef("repo", "a")

		f.pushBranch(t, "a", "a.txt", "agent\n")
		pushedTip := gittest.Run(t, repoPath, "rev-parse", "origin/a")
		reconciletest.Pushed(t, st, reconciletest.PushedOpts{
			URL: "sandbox://A", Tip: pushedTip, Base: "main", BaseTip: "m", At: testAt,
		})
		observeHead := func() bool {
			head := gittest.Run(t, repoPath, "rev-parse", "origin/a")
			forge.Seed(ghtest.Seed{PRs: []gh.PR{{Number: 1, HeadRef: "a", State: gh.Open, HeadOid: head}}})
			return f.observation(t).HeadDescends[a]
		}

		if observeHead() {
			t.Error("HeadDescends with the head at the pushed tip = true, want false")
		}
		gittest.Run(t, repoPath, "switch", "-q", "a")
		gittest.Commit(t, repoPath, "fix.txt", "hand-pushed\n")
		gittest.Run(t, repoPath, "push", "-q", "origin", "a")
		gittest.Run(t, repoPath, "switch", "-q", "main")
		if !observeHead() {
			t.Error("HeadDescends after a hand-pushed commit = false, want true")
		}
		f.pushBranch(t, "a", "other.txt", "rewritten\n")
		if observeHead() {
			t.Error("HeadDescends after a force-push = true, want false")
		}
	})

	t.Run("reads peer conflicts, reusing the last read while both tips are unmoved", func(t *testing.T) {
		t.Parallel()
		f := newObserverFixture(t)
		reconciletest.Tickets(t, f.store,
			storepkg.Ticket{URL: "sandbox://A", Repo: "repo", Branch: "a"},
			storepkg.Ticket{URL: "sandbox://B", Repo: "repo", Branch: "b"},
		)
		a, b := branchRef("repo", "a"), branchRef("repo", "b")
		f.pushBranch(t, "a", "shared.txt", "from a\n")
		f.pushBranch(t, "b", "shared.txt", "from b\n")

		first := f.observation(t)
		if !first.ConflictsWithPeer[a][b] || !first.ConflictsWithPeer[b][a] {
			t.Fatalf("ConflictsWithPeer = %v, want a and b conflicting", first.ConflictsWithPeer)
		}

		stale := first
		stale.ConflictsWithPeer = map[derive.BranchRef]map[derive.BranchRef]bool{a: {b: false}, b: {a: false}}
		if err := f.store.SaveObservation(t.Context(), stale); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}
		if got := f.observation(t).ConflictsWithPeer[a][b]; got {
			t.Errorf("ConflictsWithPeer[a][b] with unmoved tips = %v, want the last read (false) reused", got)
		}

		f.pushBranch(t, "a", "shared.txt", "from a, again\n")
		if got := f.observation(t).ConflictsWithPeer[a][b]; !got {
			t.Errorf("ConflictsWithPeer[a][b] after a moved = %v, want it read afresh (true)", got)
		}
	})
}
