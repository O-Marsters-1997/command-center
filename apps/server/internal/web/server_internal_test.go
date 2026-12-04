package web

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestServer_handle_unreachableDatabase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		path       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "refused connection",
			path:       "/",
			err:        fmt.Errorf("load home: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")}),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "database unreachable",
		},
		{
			name:       "dropped connection",
			path:       "/",
			err:        fmt.Errorf("load home: %w", driver.ErrBadConn),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "database unreachable",
		},
		{
			name:       "API path answers the banner",
			path:       apiPrefix + "/home",
			err:        driver.ErrBadConn,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   view.UnreachableBanner().Text,
		},
		{
			name:       "other failure",
			path:       "/",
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
			s.handle(func(http.ResponseWriter, *http.Request) error { return tt.err }).
				ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if w.Code != tt.wantStatus {
				t.Errorf("handle(%v) status = %d, want %d", tt.err, w.Code, tt.wantStatus)
			}
			if got := w.Body.String(); !strings.Contains(got, tt.wantBody) {
				t.Errorf("handle(%v) body = %q, want it to contain %q", tt.err, got, tt.wantBody)
			}
		})
	}
}
