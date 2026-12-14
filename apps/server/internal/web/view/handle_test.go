package view_test

import (
	"errors"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestResolveTicket(t *testing.T) {
	t.Parallel()
	tickets := []derive.Ticket{
		{URL: "https://github.com/o/r/issues/1", Repo: "o/r"},
		{URL: "https://github.com/o/r/issues/2", Repo: "o/r"},
		{URL: "sandbox://2", Repo: "o/r"},
	}
	tests := []struct {
		name    string
		ref     string
		want    derive.TicketURL
		wantErr error
	}{
		{name: "url", ref: "https://github.com/o/r/issues/1", want: "https://github.com/o/r/issues/1"},
		{name: "handle", ref: "o/r#1", want: "https://github.com/o/r/issues/1"},
		{name: "unknown handle", ref: "o/r#9", wantErr: view.ErrNoTicket},
		{name: "unknown url", ref: "https://github.com/o/r/issues/9", wantErr: view.ErrNoTicket},
		{name: "ambiguous handle", ref: "o/r#2", wantErr: view.ErrAmbiguousTicket},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := view.ResolveTicket(tickets, tt.ref)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("ResolveTicket(%q) = %q, %v; want %q, %v", tt.ref, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
