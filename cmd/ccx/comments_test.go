package main

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

type recordedRequest struct {
	Method, Path string
	Form         url.Values
}

func recordingDaemon(t *testing.T, answer func(path string) (int, string)) (*httptest.Server, func() []recordedRequest) {
	t.Helper()
	var mu sync.Mutex
	var got []recordedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		got = append(got, recordedRequest{Method: r.Method, Path: r.URL.Path, Form: r.PostForm})
		mu.Unlock()
		status, body := answer(r.URL.Path)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []recordedRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]recordedRequest(nil), got...)
	}
}

func TestRun_Comments(t *testing.T) {
	t.Parallel()
	const comment = `{"id":7,"ticket":"sandbox://CC-1","tip":"abc","path":"a.go","line":3,` +
		`"side":"new","body":"why","deleted":false}`

	tests := []struct {
		name string
		args []string
		want recordedRequest
	}{
		{
			"add",
			[]string{"comments", "add", "acme/web#1", "--path", "a.go", "--line", "3", "--side", "new", "--body", "why"},
			recordedRequest{http.MethodPost, "/api/s/acme/web/1/changes/comments",
				url.Values{"path": {"a.go"}, "line": {"3"}, "side": {"new"}, "body": {"why"}}},
		},
		{
			"edit", []string{"comments", "edit", "7", "--body", "why"},
			recordedRequest{http.MethodPost, "/api/comments/7", url.Values{"body": {"why"}}},
		},
		{"delete", []string{"comments", "delete", "7"}, recordedRequest{http.MethodPost, "/api/comments/7/delete", url.Values{}}},
		{"restore", []string{"comments", "restore", "7"}, recordedRequest{http.MethodPost, "/api/comments/7/restore", url.Values{}}},
		{
			"request changes", []string{"request-changes", "acme/web#1", "--note", "fix"},
			recordedRequest{http.MethodPost, "/api/s/acme/web/1/changes/request", url.Values{"note": {"fix"}}},
		},
		{"undo", []string{"undo", "9"}, recordedRequest{http.MethodPost, "/api/intents/9/undo", url.Values{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv, requests := recordingDaemon(t, func(string) (int, string) { return http.StatusOK, comment })
			var out bytes.Buffer
			if err := run(t.Context(), append([]string{"-url", srv.URL}, tt.args...), &out); err != nil {
				t.Fatalf("run %v: %v", tt.args, err)
			}
			if !json.Valid(out.Bytes()) {
				t.Errorf("stdout = %q, want JSON", out.String())
			}
			got := requests()
			if len(got) != 1 || got[0].Method != tt.want.Method || got[0].Path != tt.want.Path ||
				!maps.EqualFunc(got[0].Form, tt.want.Form, slices.Equal) {
				t.Errorf("requests = %+v, want [%+v]", got, tt.want)
			}
		})
	}

	t.Run("a comment output carries the ticket and deleted flag", func(t *testing.T) {
		t.Parallel()
		srv, _ := recordingDaemon(t, func(string) (int, string) { return http.StatusOK, comment })
		var out bytes.Buffer
		if err := run(t.Context(), []string{"-url", srv.URL, "comments", "delete", "7"}, &out); err != nil {
			t.Fatal(err)
		}
		var got client.CommentOutput
		if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.ID != 7 || got.Ticket != "sandbox://CC-1" {
			t.Errorf("stdout = %q (%v), want comment 7 on sandbox://CC-1", out.String(), err)
		}
	})
}

func TestRun_CommentsExitCodes(t *testing.T) {
	t.Parallel()
	srv, _ := recordingDaemon(t, func(string) (int, string) { return http.StatusConflict, "too late" })

	tests := []struct {
		name string
		args []string
		want client.ExitCode
	}{
		{"edit needs a numeric id", []string{"comments", "edit", "x", "--body", "b"}, client.ExitUsage},
		{"add needs an issue ref", []string{"comments", "add", "nonsense", "--path", "a", "--line", "1", "--side", "new", "--body", "b"}, client.ExitUsage},
		{"undo needs a numeric id", []string{"undo", "x"}, client.ExitUsage},
		{"a refused undo exits 4", []string{"undo", "9"}, client.ExitRefused},
		{"launch preview needs a feature", []string{"launch", "preview"}, client.ExitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := run(t.Context(), append([]string{"-url", srv.URL}, tt.args...), io.Discard)
			if got := exitCode(err); got != tt.want {
				t.Errorf("ccx %s exit = %v, want %v", strings.Join(tt.args, " "), got, tt.want)
			}
		})
	}
}

func TestRun_LaunchPreview(t *testing.T) {
	t.Parallel()
	srv, requests := recordingDaemon(t, func(string) (int, string) {
		return http.StatusOK, `{"feature":"f","workflow":"w","revision":0,"ready_now":[],"on_unlock":[]}`
	})
	var out bytes.Buffer
	if err := run(t.Context(), []string{"-url", srv.URL, "launch", "preview", "f", "--workflow", "w"}, &out); err != nil {
		t.Fatal(err)
	}
	var got client.LaunchPreviewOutput
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Feature != "f" {
		t.Errorf("stdout = %q (%v), want the feature's preview", out.String(), err)
	}
	if r := requests(); len(r) != 1 || r[0].Path != "/api/launch/feature-preview" {
		t.Errorf("requests = %+v, want one feature-preview GET", r)
	}
}
