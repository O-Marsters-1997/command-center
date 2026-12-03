package handlers_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
)

func TestClassify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "status error",
			err:        handlers.Errorf(http.StatusConflict, "ticket %s is busy", "t1"),
			wantStatus: http.StatusConflict,
			wantMsg:    "ticket t1 is busy",
		},
		{
			name:       "wrapped status error",
			err:        fmt.Errorf("outer: %w", handlers.Errorf(http.StatusBadRequest, "bad %q", "x")),
			wantStatus: http.StatusBadRequest,
			wantMsg:    `bad "x"`,
		},
		{
			name:       "kinded not found",
			err:        fmt.Errorf("load: %w", apperr.NotFound("no such thing")),
			wantStatus: http.StatusNotFound,
			wantMsg:    "no such thing",
		},
		{
			name:       "kinded invalid",
			err:        apperr.Invalid("bad input"),
			wantStatus: http.StatusBadRequest,
			wantMsg:    "bad input",
		},
		{
			name:       "kinded conflict",
			err:        apperr.Conflict("busy"),
			wantStatus: http.StatusConflict,
			wantMsg:    "busy",
		},
		{
			name:       "kinded unavailable",
			err:        fmt.Errorf("load home: %w", apperr.Unavailable("database unreachable")),
			wantStatus: http.StatusServiceUnavailable,
			wantMsg:    "database unreachable",
		},
		{
			name:       "other failure",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantMsg:    "internal error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			status, msg := handlers.Classify(tt.err)
			if status != tt.wantStatus || msg != tt.wantMsg {
				t.Errorf("Classify(%v) = %d, %q, want %d, %q", tt.err, status, msg, tt.wantStatus, tt.wantMsg)
			}
		})
	}
}

func TestHandle(t *testing.T) {
	t.Parallel()

	t.Run("5xx is logged and answered", func(t *testing.T) {
		t.Parallel()
		var logs bytes.Buffer
		h := handlers.Handle(slog.New(slog.NewTextHandler(&logs, nil)), func(http.ResponseWriter, *http.Request) error {
			return errors.New("boom")
		})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "internal error") {
			t.Errorf("response = %d %q, want 500 internal error", w.Code, w.Body.String())
		}
		for _, want := range []string{"request failed", "path=/x", "boom"} {
			if !strings.Contains(logs.String(), want) {
				t.Errorf("log %q does not contain %q", logs.String(), want)
			}
		}
	})

	t.Run("4xx is not logged", func(t *testing.T) {
		t.Parallel()
		var logs bytes.Buffer
		h := handlers.Handle(slog.New(slog.NewTextHandler(&logs, nil)), func(http.ResponseWriter, *http.Request) error {
			return handlers.Errorf(http.StatusBadRequest, "nope")
		})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", w.Code)
		}
		if logs.Len() != 0 {
			t.Errorf("logged %q, want nothing", logs.String())
		}
	})

	t.Run("parses the form of a POST", func(t *testing.T) {
		t.Parallel()
		var got string
		h := handlers.Handle(slog.New(slog.DiscardHandler), func(_ http.ResponseWriter, r *http.Request) error {
			got = r.PostForm.Get("a")
			return nil
		})
		r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(url.Values{"a": {"1"}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		h.ServeHTTP(httptest.NewRecorder(), r)
		if got != "1" {
			t.Errorf("PostForm a = %q, want 1", got)
		}
	})

	t.Run("malformed form is a 400", func(t *testing.T) {
		t.Parallel()
		h := handlers.Handle(slog.New(slog.DiscardHandler), func(http.ResponseWriter, *http.Request) error {
			t.Error("handler ran on a malformed form")
			return nil
		})
		r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("a=%zz"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", w.Code)
		}
	})
}
