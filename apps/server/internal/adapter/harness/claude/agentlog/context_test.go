package agentlog_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
)

func TestLastContext(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("measures the latest request out of order", func(t *testing.T) {
		t.Parallel()
		requests := []agentlog.RequestUsage{
			{At: at.Add(time.Minute), Model: "claude-opus-4", Input: 10, CacheRead: 20, CacheCreate: 30, Output: 999},
			{At: at.Add(2 * time.Minute), Model: "claude-opus-4", Input: 1, CacheRead: 2, CacheCreate: 3},
			{At: at, Model: "claude-opus-4", Input: 500},
		}
		want := agentlog.ContextUse{Used: 6, Window: agentlog.ContextWindow("claude-opus-4")}
		got, ok := agentlog.LastContext(requests).Get()
		if !ok {
			t.Fatal("LastContext = none, want some")
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("LastContext mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("none without requests or for an unknown model", func(t *testing.T) {
		t.Parallel()
		unknown := []agentlog.RequestUsage{{At: at, Model: "gpt-9", Input: 1}}
		if got := agentlog.LastContext(nil); got.IsSome() {
			t.Errorf("LastContext(nil) = %v, want none", got)
		}
		if got := agentlog.LastContext(unknown); got.IsSome() {
			t.Errorf("LastContext(unknown model) = %v, want none", got)
		}
	})
}

func TestContextWindow(t *testing.T) {
	t.Parallel()
	for _, tier := range []string{"sonnet", "opus", "haiku"} {
		if got := agentlog.ContextWindow("claude-" + tier + "-x"); got <= 0 {
			t.Errorf("ContextWindow(%s) = %d, want positive", tier, got)
		}
	}
	if got := agentlog.ContextWindow("gpt-9"); got != 0 {
		t.Errorf("ContextWindow(unknown) = %d, want 0", got)
	}
}
