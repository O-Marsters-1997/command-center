package web

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type stillClock struct{ at time.Time }

func (c stillClock) Now() time.Time { return c.at }

func TestWriteError_unreachableDatabase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "refused connection",
			err:        fmt.Errorf("load home: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")}),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "database unreachable",
		},
		{
			name:       "dropped connection",
			err:        fmt.Errorf("load home: %w", driver.ErrBadConn),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "database unreachable",
		},
		{
			name:       "other failure",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   "internal error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Server{logger: slog.New(slog.DiscardHandler)}
			w := httptest.NewRecorder()
			s.writeError(w, httptest.NewRequest(http.MethodGet, "/", nil), tt.err)
			if w.Code != tt.wantStatus {
				t.Errorf("writeError(%v) status = %d, want %d", tt.err, w.Code, tt.wantStatus)
			}
			if got := w.Body.String(); !strings.Contains(got, tt.wantBody) {
				t.Errorf("writeError(%v) body = %q, want it to contain %q", tt.err, got, tt.wantBody)
			}
		})
	}
}

func TestHandleBuild(t *testing.T) {
	t.Parallel()

	const rev = "0123456789abcdef"
	tests := []struct {
		name      string
		rev       string
		ahead     bool
		aheadErr  error
		want      string
		wantAhead bool
	}{
		{name: "current build", rev: rev, want: "0123456"},
		{name: "main moved on", rev: rev, ahead: true, want: "0123456", wantAhead: true},
		{name: "compare fails", rev: rev, aheadErr: errors.New("offline"), want: "0123456"},
		{name: "unstamped build", want: "build unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Server{
				logger: slog.New(slog.DiscardHandler),
				clock:  stillClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
				build: buildSource{rev: tt.rev, repo: "o/r", aheadOf: func(context.Context, string, string) (bool, error) {
					return tt.ahead, tt.aheadErr
				}},
			}
			w := httptest.NewRecorder()
			if err := s.handleBuild(w, httptest.NewRequest(http.MethodGet, "/build", nil)); err != nil {
				t.Fatalf("handleBuild() = %v", err)
			}
			body := w.Body.String()
			if !strings.Contains(body, tt.want) {
				t.Errorf("handleBuild() body = %q, want it to contain %q", body, tt.want)
			}
			if got := strings.Contains(body, "origin/main is ahead"); got != tt.wantAhead {
				t.Errorf("handleBuild() ahead notice = %t, want %t", got, tt.wantAhead)
			}
		})
	}
}
