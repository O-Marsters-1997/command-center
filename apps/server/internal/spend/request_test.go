package spend_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestWeight(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  spend.Request
		want float64
	}{
		{"input is 1x", spend.Request{Input: 100}, 100},
		{"5m cache write is 1.25x", spend.Request{CacheWrite5m: 100}, 125},
		{"1h cache write is 2x", spend.Request{CacheWrite1h: 100}, 200},
		{"cache read is 0.1x", spend.Request{CacheRead: 100}, 10},
		{"output is 5x", spend.Request{Output: 100}, 500},
		{"sums classes", spend.Request{Input: 10, CacheWrite5m: 8, CacheWrite1h: 5, CacheRead: 100, Output: 2}, 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := spend.Weight(tt.req, spend.Multipliers); got != tt.want {
				t.Errorf("Weight(%+v) = %v, want %v", tt.req, got, tt.want)
			}
		})
	}
}
