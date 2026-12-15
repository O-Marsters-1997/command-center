package web_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/git/gittest"
)

type clientCommentBody struct {
	ID      int64  `json:"id"`
	Ticket  string `json:"ticket"`
	Body    string `json:"body"`
	Deleted bool   `json:"deleted"`
}

func TestClientCommentRoutes(t *testing.T) {
	t.Parallel()
	st, dataDir := changesFixture(t, func(repo string) string { return gittest.Run(t, repo, "rev-parse", "cc-1") })
	server := openServer(st, fixedClock(testNow), dataDir)
	one := addComment(t, server, "1", "rename this")
	base := "/api/comments/" + strconv.FormatInt(one.ID, 10)

	edited := decode[clientCommentBody](t, do(t, server, http.MethodPost, base, req{Form: url.Values{"body": {"renamed"}}}))
	if edited.ID != one.ID || edited.Body != "renamed" || edited.Ticket == "" {
		t.Errorf("POST %s = %+v, want the edited comment with its ticket", base, edited)
	}

	deleted := decode[clientCommentBody](t, do(t, server, http.MethodPost, base+"/delete", req{}))
	if !deleted.Deleted {
		t.Errorf("POST %s/delete = %+v, want deleted", base, deleted)
	}
	if left := getChanges(t, server).Comments["src/a.go"]; len(left) != 0 {
		t.Errorf("GET %s comments after delete = %+v, want none", changesAPI, left)
	}

	restored := decode[clientCommentBody](t, do(t, server, http.MethodPost, base+"/restore", req{}))
	if restored.Deleted || restored.ID != one.ID {
		t.Errorf("POST %s/restore = %+v, want the same comment live again", base, restored)
	}
	if back := getChanges(t, server).Comments["src/a.go"]; len(back) != 1 || back[0].ID != one.ID {
		t.Errorf("GET %s comments after restore = %+v, want the original", changesAPI, back)
	}

	if rec := do(t, server, http.MethodPost, "/api/comments/999999/delete", req{}); rec.Code != http.StatusNotFound {
		t.Errorf("POST delete of an unknown comment = %d, want 404", rec.Code)
	}
}

func TestIntentUndoRoute(t *testing.T) {
	t.Parallel()
	server := newServer(seededStore(t, testNow), testNow)
	if rec := do(t, server, http.MethodPost, "/api/intents/abc/undo", req{}); rec.Code != http.StatusBadRequest {
		t.Errorf("POST undo of a non-numeric intent = %d, want 400", rec.Code)
	}
}

func TestFeaturePreviewRoute(t *testing.T) {
	t.Parallel()
	server := newServer(seededStore(t, testNow), testNow)
	if rec := do(t, server, http.MethodGet, "/api/launch/feature-preview", req{}); rec.Code != http.StatusBadRequest {
		t.Errorf("GET feature-preview with no feature = %d, want 400", rec.Code)
	}
	rec := do(t, server, http.MethodGet, "/api/launch/feature-preview?feature=nope", req{})
	got := decode[struct {
		Refusal *string `json:"refusal"`
	}](t, rec)
	if rec.Code != http.StatusOK || got.Refusal == nil {
		t.Errorf("GET feature-preview of an empty feature = %d %+v, want 200 with a refusal", rec.Code, got)
	}
}
