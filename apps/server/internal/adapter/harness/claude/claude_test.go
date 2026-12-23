package claude_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

func TestHarness_Statusline(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	h := claude.Harness{Now: func() time.Time { return at }}

	payload := []byte(`{"rate_limits":{"five_hour":{"used_percentage":40,"resets_at":1800000000}}}`)
	got, err := h.Statusline(payload)
	if err != nil {
		t.Fatalf("Statusline() error = %v", err)
	}
	want := []spend.Reading{{
		At: at, Window: spend.FiveHour, Utilization: 0.4, ResetsAt: time.Unix(1800000000, 0).UTC(),
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Statusline() (-want +got):\n%s", diff)
	}
}

func TestHarness_Outcome(t *testing.T) {
	t.Parallel()
	none := option.None[string]()
	tests := []struct {
		name, result     string
		handoff, verdict option.Option[string]
	}{
		{name: "no verdict line", result: `done`, handoff: option.Some("done"), verdict: none},
		{
			name: "verdict last", result: `two findings\nVERDICT: findings\n`,
			handoff: option.Some("two findings"), verdict: option.Some("findings"),
		},
		{name: "verdict only", result: `VERDICT: clean`, handoff: none, verdict: option.Some("clean")},
		{
			name: "verdict not last", result: `VERDICT: clean\nand more`,
			handoff: option.Some("VERDICT: clean\nand more"), verdict: none,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "run.jsonl")
			line := `{"type":"result","result":"` + tt.result + `"}` + "\n"
			if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
				t.Fatalf("write log: %v", err)
			}
			got, err := claude.Harness{}.Outcome(harness.RunFiles{LogPath: path})
			if err != nil {
				t.Fatalf("Outcome() error = %v", err)
			}
			if got.Handoff != tt.handoff || got.Verdict != tt.verdict {
				t.Errorf("Outcome() = handoff %v, verdict %v, want %v, %v",
					got.Handoff, got.Verdict, tt.handoff, tt.verdict)
			}
		})
	}
}

func TestHarness_Resumable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "-repo"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "-repo", "abc.jsonl"), nil, 0o600); err != nil {
		t.Fatalf("write session: %v", err)
	}
	h := claude.Harness{ProjectsDir: dir}

	if !h.Resumable("abc") {
		t.Error("Resumable(abc) = false, want true")
	}
	if h.Resumable("missing") || h.Resumable("") {
		t.Error("Resumable(missing or empty) = true, want false")
	}
}
