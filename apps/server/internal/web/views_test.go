package web

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
)

func TestKinded(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "refused connection",
			err:        fmt.Errorf("load home: %w", &net.OpError{Op: "dial", Err: errors.New("refused")}),
			wantStatus: http.StatusServiceUnavailable,
			wantMsg:    "database unreachable",
		},
		{
			name:       "dropped connection",
			err:        fmt.Errorf("load home: %w", driver.ErrBadConn),
			wantStatus: http.StatusServiceUnavailable,
			wantMsg:    "database unreachable",
		},
		{
			name:       "unknown ticket",
			err:        fmt.Errorf("%w %q", derive.ErrUnknownTicket, "t9"),
			wantStatus: http.StatusBadRequest,
			wantMsg:    "unknown ticket",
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
			status, msg := handlers.Classify(kinded(tt.err))
			if status != tt.wantStatus || msg != tt.wantMsg {
				t.Errorf("Classify(kinded(%v)) = %d, %q, want %d, %q", tt.err, status, msg, tt.wantStatus, tt.wantMsg)
			}
		})
	}
}
