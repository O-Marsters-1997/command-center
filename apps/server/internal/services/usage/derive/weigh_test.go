package derive_test

import (
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestSumWeight(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	inside := spend.Request{At: at, Model: "claude-sonnet-5", Input: 1}
	outside := spend.Request{At: at.Add(time.Hour), Model: "claude-sonnet-5", Input: 1}

	tests := []struct {
		name     string
		requests []spend.Request
		want     float64
	}{
		{
			name:     "a request inside the window counts its token weight",
			requests: []spend.Request{inside},
			want:     spend.WeightOf(inside),
		},
		{name: "a request outside the window counts nothing", requests: []spend.Request{outside}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := derive.SumWeight(tt.requests, at, at.Add(time.Minute)); got != tt.want {
				t.Errorf("SumWeight(%s) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
