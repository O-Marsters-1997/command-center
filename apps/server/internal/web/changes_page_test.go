package web_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/review"
)

var awaitingSettings = map[string]derive.RepoSettings{"acme/web": {Raise: derive.RaiseManual}}

const changesAPI = "/api/s/acme/web/1/changes"

type commentBody struct {
	ID   int64  `json:"id"`
	Path string `json:"path"`
	Line int    `json:"line"`
	Side string `json:"side"`
	Hunk string `json:"hunk"`
	Body string `json:"body"`
	Tip  string `json:"tip"`
}

type changesBody struct {
	Tip         string `json:"tip"`
	Branch      string `json:"branch"`
	Added       int    `json:"added"`
	Deleted     int    `json:"deleted"`
	CanFollowUp bool   `json:"can_follow_up"`
	CanRaise    bool   `json:"can_raise"`
	Reason      string `json:"reason"`
	Files       []struct {
		ID        string          `json:"id"`
		Path      string          `json:"Path"`
		DiffHash  string          `json:"diff_hash"`
		Protected json.RawMessage `json:"protected"`
	} `json:"files"`
	Comments map[string][]commentBody `json:"comments"`
	Request  requestBody              `json:"request"`
}

type requestBody struct {
	CanSend bool   `json:"can_send"`
	Why     string `json:"why"`
	Preview struct {
		Note string `json:"note"`
	} `json:"preview"`
	Comments []commentBody `json:"comments"`
}

func decode[T any](t *testing.T, rec resp) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(rec.Body), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	return v
}

func getChanges(t *testing.T, server http.Handler) changesBody {
	t.Helper()
	rec := do(t, server, http.MethodGet, changesAPI, req{})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %q, want 200", changesAPI, rec.Code, rec.Body)
	}
	return decode[changesBody](t, rec)
}

func addComment(t *testing.T, server http.Handler, line, body string) commentBody {
	t.Helper()
	form := url.Values{"path": {"src/a.go"}, "side": {"new"}, "line": {line}, "body": {body}}
	rec := do(t, server, http.MethodPost, changesAPI+"/comments", req{Form: form})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST comment = %d %q, want 200", rec.Code, rec.Body)
	}
	return decode[commentBody](t, rec)
}

func changesFixture(t *testing.T, tip func(repo string) string) (*storepkg.Store, string) {
	t.Helper()
	return changesFixtureAs(t, derive.OutcomeFailed, nil, tip)
}

func changesFixtureAs(
	t *testing.T, outcome derive.Outcome, settings map[string]derive.RepoSettings, tip func(repo string) string,
) (*storepkg.Store, string) {
	t.Helper()
	repo := gittest.Init(t)
	gittest.Run(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	gittest.Run(t, repo, "switch", "-q", "-c", "cc-1")
	gittest.Commit(t, repo, ".github/ci.yml", "on: push\n")
	gittest.Commit(t, repo, "src/a.go", "package a\n")

	dataDir := t.TempDir()
	checkout := config.CheckoutPath(dataDir, "acme/web")
	if err := os.MkdirAll(filepath.Dir(checkout), 0o700); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(checkout), err)
	}
	if err := os.Symlink(repo, checkout); err != nil {
		t.Fatalf("Symlink(%q): %v", checkout, err)
	}

	st, _ := sessionStoreEnding(t, sessionRunOpts{Kind: "agent", Prompt: "p", Outcome: outcome})
	obs := derive.Observation{
		ObservedAt: testNow,
		Settings:   settings,
		Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {}},
		LocalTips:  map[derive.BranchRef]derive.SHA{},
	}
	if sha := tip(repo); sha != "" {
		obs.LocalTips[branchRef("acme/web", "cc-1")] = derive.SHA(sha)
	}
	if err := st.SaveObservation(t.Context(), obs); err != nil {
		t.Fatalf("SaveObservation: %v", err)
	}
	return st, dataDir
}

func TestChangesPage(t *testing.T) {
	t.Parallel()

	t.Run("lists every changed file with totals, protected paths and a diff hash", func(t *testing.T) {
		t.Parallel()
		var sha string
		st, dataDir := changesFixture(t, func(repo string) string {
			sha = gittest.Run(t, repo, "rev-parse", "cc-1")
			return sha
		})
		got := getChanges(t, openServer(st, fixedClock(testNow), dataDir))

		if len(got.Files) != 2 || got.Added != 2 || got.Tip != sha {
			t.Fatalf("GET %s files, added, tip = %d, %d, %q, want 2, 2, %q", changesAPI, len(got.Files), got.Added, got.Tip, sha)
		}
		if got.Branch != "cc-1" {
			t.Errorf("GET %s branch = %q, want %q", changesAPI, got.Branch, "cc-1")
		}
		protected := 0
		for _, f := range got.Files {
			if f.DiffHash == "" {
				t.Errorf("GET %s file %q has no diff_hash", changesAPI, f.Path)
			}
			if string(f.Protected) != "null" {
				protected++
			}
		}
		if protected != 1 {
			t.Errorf("GET %s protected files = %d, want 1", changesAPI, protected)
		}
	})

	t.Run("the session page counts the files the review lists", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		rec := do(t, openServer(st, fixedClock(testNow), dataDir), http.MethodGet, "/api/s/acme/web/1", req{})
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/s/acme/web/1 = %d %q, want 200", rec.Code, rec.Body)
		}
		if got := decode[struct {
			ReviewFiles int `json:"review_files"`
		}](t, rec).ReviewFiles; got != 2 {
			t.Errorf("GET /api/s/acme/web/1 review_files = %d, want 2", got)
		}
	})

	t.Run("the session page still loads when the diff cannot be read", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(string) string { return "0123456789abcdef0123456789abcdef01234567" })
		rec := do(t, openServer(st, fixedClock(testNow), dataDir), http.MethodGet, "/api/s/acme/web/1", req{})
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/s/acme/web/1 = %d %q, want 200", rec.Code, rec.Body)
		}
		if got := decode[struct {
			ReviewFiles int `json:"review_files"`
		}](t, rec).ReviewFiles; got != 0 {
			t.Errorf("GET /api/s/acme/web/1 review_files = %d, want 0", got)
		}
	})

	t.Run("the shell serves the page path", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		rec := do(t, openServer(st, fixedClock(testNow), dataDir), http.MethodGet, "/s/acme/web/1/changes", req{})
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body, `id="app"`) {
			t.Errorf("GET /s/acme/web/1/changes = %d %q, want the shell", rec.Code, rec.Body)
		}
	})

	t.Run("a comment persists on its line and deleting it removes it", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		server := openServer(st, fixedClock(testNow), dataDir)

		posted := addComment(t, server, "1", "rename this")
		if posted.ID == 0 || !strings.HasPrefix(posted.Hunk, "@@") || !strings.HasSuffix(posted.Hunk, "+package a") {
			t.Fatalf("POST comment = %+v, want an id and the hunk through the line", posted)
		}
		got := getChanges(t, server)
		if on := got.Comments["src/a.go"]; len(on) != 1 || on[0].Body != "rename this" || on[0].Line != 1 {
			t.Fatalf("GET %s comments = %+v, want one on line 1", changesAPI, got.Comments)
		}
		if len(got.Request.Comments) != 1 {
			t.Errorf("GET %s request comments = %d, want 1", changesAPI, len(got.Request.Comments))
		}

		deletePath := changesAPI + "/comments/" + strconv.FormatInt(posted.ID, 10) + "/delete"
		if rec := do(t, server, http.MethodPost, deletePath, req{}); rec.Code != http.StatusNoContent {
			t.Fatalf("POST delete = %d %q, want 204", rec.Code, rec.Body)
		}
		if left := getChanges(t, server).Comments; len(left) != 0 {
			t.Errorf("GET %s comments after delete = %+v, want none", changesAPI, left)
		}
	})

	t.Run("a comment is edited in place and a deleted one is restored by its undo", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		server := openServer(st, fixedClock(testNow), dataDir)
		one := addComment(t, server, "1", "rename this")
		base := changesAPI + "/comments/" + strconv.FormatInt(one.ID, 10)

		edited := do(t, server, http.MethodPost, base, req{Form: url.Values{"body": {"first\nsecond"}}})
		if got := decode[commentBody](t, edited); edited.Code != http.StatusOK || got.Body != "first\nsecond" {
			t.Fatalf("POST edit = %d %+v, want 200 with the line break kept", edited.Code, got)
		}
		blank := do(t, server, http.MethodPost, base, req{Form: url.Values{"body": {"  "}}})
		if blank.Code != http.StatusBadRequest {
			t.Errorf("POST edit with a blank body = %d, want %d", blank.Code, http.StatusBadRequest)
		}

		if rec := do(t, server, http.MethodPost, base+"/delete", req{}); rec.Code != http.StatusNoContent {
			t.Fatalf("POST delete = %d, want 204", rec.Code)
		}
		restore := url.Values{
			"tip": {one.Tip}, "path": {one.Path}, "side": {one.Side},
			"line": {strconv.Itoa(one.Line)}, "hunk": {one.Hunk}, "body": {"first\nsecond"},
		}
		restored := do(t, server, http.MethodPost, changesAPI+"/comments/restore", req{Form: restore})
		if got := decode[commentBody](t, restored); restored.Code != http.StatusOK || got.ID == 0 || got.Hunk != one.Hunk {
			t.Fatalf("POST restore = %d %+v, want 200 with a new id and the original hunk", restored.Code, got)
		}
		on := getChanges(t, server).Comments["src/a.go"]
		if len(on) != 1 || !strings.HasPrefix(on[0].Body, "first") {
			t.Errorf("GET %s comments after undo = %+v, want one reading %q", changesAPI, on, "first")
		}
	})

	t.Run("request changes queues one follow-up quoting the comments and clears them", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		server := openServer(st, fixedClock(testNow), dataDir)
		addComment(t, server, "1", "rename this")

		note := url.Values{"note": {"mind the API"}}
		rec := do(t, server, http.MethodPost, changesAPI+"/request", req{Form: note})
		if rec.Code != http.StatusOK {
			t.Fatalf("POST request = %d %q, want 200", rec.Code, rec.Body)
		}
		comments, err := review.New(cctest.Pool(st), nil).Comments(t.Context(), string(sessionTicket))
		if err != nil || len(comments) != 0 {
			t.Errorf("Comments after request = %v, %v, want none", comments, err)
		}
		intents, err := st.PendingIntents(t.Context(), derive.VerbFollowUp)
		if err != nil || len(intents) != 1 {
			t.Fatalf("PendingVerbIntents(follow-up) = %v, %v, want one", intents, err)
		}
		payload := storepkg.DecodeFollowUpPayload(intents[0].Payload)
		if payload.Message != "mind the API" {
			t.Errorf("follow-up message = %q, want the note alone", payload.Message)
		}
		if len(payload.Comments) != 1 {
			t.Fatalf("follow-up comments = %v, want one", payload.Comments)
		}
		got := payload.Comments[0]
		if got.Path != "src/a.go" || got.Line != 1 || got.Side != derive.SideNew || got.Body != "rename this" ||
			!strings.Contains(got.Hunk, "+package a") {
			t.Errorf("follow-up comment = %+v, want src/a.go new line 1 %q on its hunk", got, "rename this")
		}
	})

	t.Run("request changes is refused with the reason where follow-up is not offered", func(t *testing.T) {
		t.Parallel()
		var sha string
		st, dataDir := changesFixture(t, func(repo string) string {
			sha = gittest.Run(t, repo, "rev-parse", "cc-1")
			return sha
		})
		obs := derive.Observation{
			ObservedAt: testNow,
			Runs:       map[derive.TicketURL]derive.RunObservation{sessionTicket: {}},
			LocalTips:  map[derive.BranchRef]derive.SHA{branchRef("acme/web", "cc-1"): derive.SHA(sha)},
			PRs:        map[derive.BranchRef]derive.PR{branchRef("acme/web", "cc-1"): {Number: 7, State: derive.Merged}},
		}
		if err := st.SaveObservation(t.Context(), obs); err != nil {
			t.Fatalf("SaveObservation: %v", err)
		}
		server := openServer(st, fixedClock(testNow), dataDir)

		got := getChanges(t, server)
		if got.CanFollowUp || !strings.Contains(got.Reason, "merged") || got.Request.CanSend {
			t.Errorf("GET %s can_follow_up, reason, can_send = %v, %q, %v, want refused with the merged reason",
				changesAPI, got.CanFollowUp, got.Reason, got.Request.CanSend)
		}
		rec := do(t, server, http.MethodPost, changesAPI+"/request", req{Form: url.Values{"note": {"x"}}})
		if rec.Code != http.StatusConflict {
			t.Errorf("POST request = %d, want %d", rec.Code, http.StatusConflict)
		}
		intents, err := st.PendingIntents(t.Context(), derive.VerbFollowUp)
		if err != nil || len(intents) != 0 {
			t.Errorf("PendingVerbIntents(follow-up) = %v, %v, want none", intents, err)
		}
	})

	t.Run("sending names the chosen model and effort", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		server := openServer(st, fixedClock(testNow), dataDir)
		addComment(t, server, "1", "rename this")

		send := url.Values{"note": {"mind the API"}, "model": {"opus"}, "effort": {"high"}}
		rec := do(t, server, http.MethodPost, changesAPI+"/request", req{Form: send})
		if got := decode[struct {
			Meta     string        `json:"meta"`
			Comments []commentBody `json:"comments"`
		}](t, rec); rec.Code != http.StatusOK || got.Meta != "1 comment · opus · high" || len(got.Comments) != 1 {
			t.Fatalf("POST request = %d %+v, want the sent state naming comment, model and effort", rec.Code, got)
		}
		intents, err := st.PendingIntents(t.Context(), derive.VerbFollowUp)
		if err != nil || len(intents) != 1 {
			t.Fatalf("PendingVerbIntents(follow-up) = %v, %v, want one", intents, err)
		}
		payload := storepkg.DecodeFollowUpPayload(intents[0].Payload)
		if payload.Model != "opus" || payload.Effort != workflow.EffortHigh {
			t.Errorf("follow-up model, effort = %q, %q, want opus, high", payload.Model, payload.Effort)
		}
	})

	t.Run("request changes refuses an unknown model", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		server := openServer(st, fixedClock(testNow), dataDir)
		send := url.Values{"note": {"x"}, "model": {"gpt"}}
		rec := do(t, server, http.MethodPost, changesAPI+"/request", req{Form: send})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST request with model gpt = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("the preview marks the typed note and disables send when there is nothing to send", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		server := openServer(st, fixedClock(testNow), dataDir)

		empty := decode[requestBody](t, do(t, server, http.MethodGet, changesAPI+"/request", req{}))
		if empty.CanSend || empty.Why == "" {
			t.Errorf("GET request with no note or comments = %+v, want send disabled with a reason", empty)
		}
		typed := decode[requestBody](t, do(t, server, http.MethodGet, changesAPI+"/request?note=mind+the+API", req{}))
		if !typed.CanSend || typed.Preview.Note != "mind the API" {
			t.Errorf("GET request with a note = %+v, want send enabled and the note marked", typed)
		}
	})

	t.Run("a comment on a line outside the diff is refused", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
		form := url.Values{"path": {"src/a.go"}, "side": {"new"}, "line": {"99"}, "body": {"x"}}
		server := openServer(st, fixedClock(testNow), dataDir)
		rec := do(t, server, http.MethodPost, changesAPI+"/comments", req{Form: form})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST comment on line 99 = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("raise queues the posted sha, clears comments and returns the PR link once consumed", func(t *testing.T) {
		t.Parallel()
		var sha string
		st, dataDir := changesFixtureAs(t, derive.OutcomePush, awaitingSettings, func(repo string) string {
			sha = gittest.Run(t, repo, "rev-parse", "cc-1")
			return sha
		})
		server := openServer(st, fixedClock(testNow), dataDir)
		addComment(t, server, "1", "rename this")

		if got := getChanges(t, server); !got.CanRaise {
			t.Errorf("GET %s can_raise = false, want true", changesAPI)
		}

		consumer := make(chan error, 1)
		go func() {
			poll := time.NewTicker(10 * time.Millisecond)
			defer poll.Stop()
			for ; t.Context().Err() == nil; <-poll.C {
				intents, err := st.PendingIntents(t.Context(), derive.VerbRaise)
				if err != nil {
					consumer <- err
					return
				}
				if len(intents) > 0 {
					if got := intents[0].Payload; got != sha {
						consumer <- errors.New("raise payload = " + got + ", want " + sha)
						return
					}
					push := storepkg.Push{
						Ticket: sessionTicket, Tip: derive.SHA(sha), BaseSHA: derive.SHA(sha), BaseBranch: "main", At: testNow,
					}
					if err := st.RecordPush(t.Context(), push); err != nil {
						consumer <- err
						return
					}
					consumer <- st.Consume(t.Context(), intents[0].ID, storepkg.Consumption{At: testNow})
					for ; t.Context().Err() == nil; <-poll.C {
						republish(t, server)
					}
					return
				}
			}
		}()
		rec := do(t, server, http.MethodPost, changesAPI+"/raise", req{Form: url.Values{"sha": {sha}}})
		if err := <-consumer; err != nil {
			t.Fatalf("consuming the raise intent: %v", err)
		}
		if got := decode[struct {
			PRURL string `json:"prurl"`
		}](t, rec); rec.Code != http.StatusOK || got.PRURL == "" {
			t.Fatalf("POST raise = %d %q, want 200 with a PR link", rec.Code, rec.Body)
		}
		comments, err := review.New(cctest.Pool(st), nil).Comments(t.Context(), string(sessionTicket))
		if err != nil || len(comments) != 0 {
			t.Errorf("Comments after raise = %v, %v, want none", comments, err)
		}
	})

	t.Run("raise is refused where the ticket is not awaiting PR", func(t *testing.T) {
		t.Parallel()
		var sha string
		st, dataDir := changesFixture(t, func(repo string) string {
			sha = gittest.Run(t, repo, "rev-parse", "cc-1")
			return sha
		})
		server := openServer(st, fixedClock(testNow), dataDir)
		rec := do(t, server, http.MethodPost, changesAPI+"/raise", req{Form: url.Values{"sha": {sha}}})
		if rec.Code != http.StatusConflict {
			t.Errorf("POST raise = %d, want %d", rec.Code, http.StatusConflict)
		}
		intents, err := st.PendingIntents(t.Context(), derive.VerbRaise)
		if err != nil || len(intents) != 0 {
			t.Errorf("PendingVerbIntents(raise) = %v, %v, want none", intents, err)
		}
	})

	t.Run("a ticket with no local tip is not found", func(t *testing.T) {
		t.Parallel()
		st, dataDir := changesFixture(t, func(string) string { return "" })
		rec := do(t, openServer(st, fixedClock(testNow), dataDir), http.MethodGet, changesAPI, req{})
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", changesAPI, rec.Code, http.StatusNotFound)
		}
	})
}
