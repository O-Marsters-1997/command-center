package loop_test

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/O-Marsters-1997/treepad"
	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/gh/ghtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/loop"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/published/publishedtest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/stream"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

var defaultRef = reconciletest.DefaultRef

var discardLog = slog.New(slog.DiscardHandler)

func branchRef(repo, branch string) derive.BranchRef {
	return derive.BranchRef{Repo: repo, Branch: branch}
}

func intentOf(t *testing.T, store *storepkg.Store, verb derive.Verb) derive.IntentRecord {
	t.Helper()
	records, err := store.IntentHistory(t.Context(), time.Unix(0, 0))
	if err != nil {
		t.Fatalf("IntentHistory: %v", err)
	}
	for _, r := range records {
		if r.Verb == verb {
			return r
		}
	}
	t.Fatalf("IntentHistory() = %+v, want a %s intent", records, verb)
	return derive.IntentRecord{}
}

func openStore(t *testing.T) *storepkg.Store {
	t.Helper()
	return cctest.Store(t)
}

func repoWithOrigin(t *testing.T) (root, repoPath string) {
	t.Helper()
	root = t.TempDir()
	repoPath = config.CheckoutPath(root, "repo")
	remote := filepath.Join(root, "remote.git")
	seed := gittest.Init(t)
	gittest.Run(t, ".", "init", "-q", "-b", "main", "--bare", remote)
	if err := os.MkdirAll(filepath.Dir(repoPath), 0o700); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(repoPath), err)
	}
	gittest.Run(t, ".", "clone", "-q", seed, repoPath)
	for key, value := range map[string]string{"user.name": "t", "user.email": "t@example.com", "commit.gpgsign": "false"} {
		gittest.Run(t, repoPath, "config", "--local", key, value)
	}
	gittest.Run(t, repoPath, "remote", "set-url", "origin", remote)
	gittest.Run(t, repoPath, "push", "-q", "-u", "origin", "main")
	gittest.Run(t, repoPath, "fetch", "-q", "origin")
	return root, repoPath
}

func cutWorktree(t *testing.T, repoPath, branch string) string {
	t.Helper()
	worktreePath := filepath.Join(t.TempDir(), "wt-"+branch)
	gittest.Run(t, repoPath, "worktree", "add", "-b", branch, worktreePath, "origin/main")
	return worktreePath
}

var errForge = errors.New("forge refused")

type failingCreate struct{ *ghtest.Forge }

func (f failingCreate) CreatePR(_ context.Context, repo string, req gh.CreatePR) (gh.PR, error) {
	f.Record(ghtest.Call{
		Method: "CreatePR",
		Repo:   repo,
		Base:   req.Base,
		Title:  req.Title,
		Body:   req.Body,
		Draft:  req.Draft,
		Labels: req.Labels,
	})
	return gh.PR{}, errForge
}

type failingReady struct{ *ghtest.Forge }

func (f failingReady) Ready(_ context.Context, repo, branch string) error {
	f.Record(ghtest.Call{Method: "Ready", Repo: repo, Branch: branch})
	return fmt.Errorf("fake gh: pr ready failed: %w", errForge)
}

type failingCloseIssue struct{ *ghtest.Forge }

func (f failingCloseIssue) CloseIssue(_ context.Context, repo, issue string) error {
	f.Record(ghtest.Call{Method: "CloseIssue", Repo: repo, Issue: issue})
	return errForge
}

type failingEdit struct{ *ghtest.Forge }

func (f failingEdit) Edit(_ context.Context, repo, branch, base string) error {
	f.Record(ghtest.Call{Method: "Edit", Repo: repo, Branch: branch, Base: base})
	return errForge
}

type failingCut struct{ git.Library }

func (failingCut) New(context.Context, string, string, string) error { return errForge }

type postHookWorktrees struct{ git.Library }

func (w postHookWorktrees) New(ctx context.Context, repoPath, branch, baseRef string) error {
	if err := w.Library.New(ctx, repoPath, branch, baseRef); err != nil {
		return err
	}
	return fmt.Errorf("run post hook: %w", treepad.ErrPostHook)
}

func (w postHookWorktrees) Remove(ctx context.Context, repoPath, branch string) error {
	if err := w.Library.Remove(ctx, repoPath, branch); err != nil {
		return err
	}
	return fmt.Errorf("run post hook: %w", treepad.ErrPostHook)
}

type failingRemove struct{ git.Library }

func (failingRemove) Remove(context.Context, string, string) error { return errForge }

func testConfigAndWorkspace(
	t *testing.T, root string, maxAgents int, agentCommand []string,
) (config.Config, config.Workspace) {
	t.Helper()
	cfg := config.Config{DataDir: root, MaxAgents: max(maxAgents, 1), MaxCommands: 1, AgentCommand: agentCommand}
	ws := config.Workspace{
		RunsDir:      t.TempDir(),
		SettingsPath: filepath.Join(t.TempDir(), "agent.json"),
	}
	return cfg, ws
}

func pushSettingsFile(t *testing.T, repoPath, body string) {
	t.Helper()
	gittest.Commit(t, repoPath, config.SettingsFile, body)
	gittest.Run(t, repoPath, "push", "-q", "origin", "main")
}

func trackRepo(t *testing.T, store *storepkg.Store, name, remote string) {
	t.Helper()
	repo := repos.Repo{Name: name, Remote: remote, Phase: derive.RepoReady, TrackedAt: testAt}
	if err := reposOf(store).UpsertRepo(t.Context(), repo); err != nil {
		t.Fatalf("UpsertRepo(%q): %v", name, err)
	}
}

var update = flag.Bool("update", false, "regenerate golden files")

var questionPath = regexp.MustCompile(`<runs>/[0-9]+\.question`)

func assertPromptGolden(t *testing.T, path, prompt, runsDir string) {
	t.Helper()
	normalized := strings.ReplaceAll(prompt, runsDir, "<runs>")
	assertGolden(t, path, []byte(questionPath.ReplaceAllString(normalized, "<runs>/<run>.question")))
}

func assertGolden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatalf("WriteFile golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile golden (regenerate with -update): %v", err)
	}
	if strings.HasSuffix(path, ".json") {
		got = canonicalJSON(t, got)
		want = canonicalJSON(t, want)
	}
	if diff := cmp.Diff(string(want), string(got)); diff != "" {
		t.Errorf("%s mismatch (-want +got), rerun with -update to accept:\n%s", path, diff)
	}
}

func canonicalJSON(t *testing.T, raw []byte) []byte {
	t.Helper()
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode golden JSON: %v", err)
	}
	canonical, err := json.MarshalIndent(decoded, "", "  ")
	if err != nil {
		t.Fatalf("encode golden JSON: %v", err)
	}
	return canonical
}

var republishers sync.Map

func openServer(st *storepkg.Store, clock loop.Clock, dataDir string, opts ...web.Option) *web.Server {
	spender := usage.New(cctest.Pool(st), nil)
	rec := reconcile.New(st, spender, config.Config{}, reconciletest.BuiltinSource())
	board := published.New(stream.Discard{})
	deps := web.Deps{
		Logger: discardLog, Usage: spender, Reconcile: rec, Board: board,
		Repos: repos.New(cctest.Pool(st), nil, nil, nil, nil), Clock: clock, DataDir: dataDir,
	}
	server := web.NewServer(deps, opts...)
	republishers.Store(server, func(ctx context.Context) error {
		return publishedtest.Publish(ctx, rec, board, clock.Now())
	})
	return server
}

type boardRow struct {
	URL   string `json:"url"`
	State string `json:"label"`
}

func rowFor(t *testing.T, server *web.Server, ticketURL string) boardRow {
	t.Helper()
	var board struct {
		Sections []struct {
			Rows []boardRow `json:"rows"`
		} `json:"sections"`
	}
	if err := json.Unmarshal([]byte(renderPath(t, server, "/api/tickets")), &board); err != nil {
		t.Fatalf("GET /api/tickets: decode: %v", err)
	}
	for _, section := range board.Sections {
		for _, row := range section.Rows {
			if row.URL == ticketURL {
				return row
			}
		}
	}
	t.Fatalf("no board row for %s", ticketURL)
	return boardRow{}
}

func renderPath(t *testing.T, server *web.Server, path string) string {
	t.Helper()
	if republish, ok := republishers.Load(server); ok {
		if err := republish.(func(context.Context) error)(t.Context()); err != nil {
			t.Fatalf("publish frame: %v", err)
		}
	}
	rec := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	server.ServeHTTP(rec, request)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200: %s", path, rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func runOnce(t *testing.T, lp *loop.Loop) {
	t.Helper()
	if err := lp.RunOnce(t.Context()); err != nil {
		t.Fatalf("RunOnce() error = %v", err)
	}
}

func hasEvent(events []storepkg.Event, kind storepkg.EventKind, detailSubstring string) bool {
	for _, e := range events {
		if e.Kind == kind && strings.Contains(e.Detail, detailSubstring) {
			return true
		}
	}
	return false
}

func runGitAllowingFailure(t *testing.T, dir string, args ...string) ([]byte, error) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = os.Environ()
	return cmd.CombinedOutput()
}
