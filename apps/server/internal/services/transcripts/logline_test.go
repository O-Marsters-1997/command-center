package transcripts_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
)

func TestLineOf(t *testing.T) {
	t.Parallel()

	t.Run("shape by kind", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			kind harness.Kind
			want transcripts.LineShape
		}{
			{kind: harness.EventSay, want: transcripts.LineSay},
			{kind: harness.EventSkill, want: transcripts.LineSkill},
			{kind: harness.EventRecord, want: transcripts.LineRecord},
			{kind: harness.EventCommit, want: transcripts.LineCall},
			{kind: harness.EventCmd, want: transcripts.LineCall},
			{kind: harness.EventFail, want: transcripts.LineCall},
			{kind: harness.EventTool, want: transcripts.LineCall},
		}
		for _, tt := range tests {
			t.Run(tt.kind.String(), func(t *testing.T) {
				t.Parallel()
				if got := transcripts.LineOf(harness.Event{Kind: tt.kind}).Shape; got != tt.want {
					t.Errorf("LineOf(%s).Shape = %q, want %q", tt.kind, got, tt.want)
				}
			})
		}
	})

	t.Run("flattens a multi-line argument", func(t *testing.T) {
		t.Parallel()
		line := transcripts.LineOf(harness.Event{Kind: harness.EventSkill, Tool: "tdd", Detail: "one\ntwo"})
		if line.Arg != "one two" {
			t.Errorf("LineOf(skill).Arg = %q, want %q", line.Arg, "one two")
		}
	})

	t.Run("command result", func(t *testing.T) {
		t.Parallel()
		type result struct {
			Result, Output string
			Failed         bool
		}
		tests := []struct {
			name  string
			event harness.Event
			want  result
		}{
			{
				name:  "a pass shows a tick and its duration, and keeps its output",
				event: harness.Event{Kind: harness.EventCmd, Done: true, Elapsed: 1200 * time.Millisecond, Output: "ok"},
				want:  result{Result: "✓ 1.2s", Output: "ok"},
			},
			{
				name:  "a failure shows its exit code and keeps its output",
				event: harness.Event{Kind: harness.EventCmd, Done: true, ExitCode: 2, Elapsed: 3 * time.Second, Output: "boom"},
				want:  result{Result: "exit 2 3s", Output: "boom", Failed: true},
			},
			{
				name:  "interrupted is not a pass",
				event: harness.Event{Kind: harness.EventCmd, Done: true, Interrupted: true},
				want:  result{Result: "interrupted", Failed: true},
			},
			{name: "no result yet is running", event: harness.Event{Kind: harness.EventCmd}, want: result{Result: "running"}},
			{
				name:  "a result with no duration shows none",
				event: harness.Event{Kind: harness.EventCmd, Done: true},
				want:  result{Result: "✓"},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				line := transcripts.LineOf(tt.event)
				got := result{Result: line.Result, Output: line.Output, Failed: line.Failed}
				if diff := cmp.Diff(tt.want, got); diff != "" {
					t.Errorf("LineOf(%+v) mismatch (-want +got):\n%s", tt.event, diff)
				}
			})
		}
	})

	t.Run("records", func(t *testing.T) {
		t.Parallel()
		type record struct{ Verb, Arg, Href string }
		tests := []struct {
			name  string
			event reconcile.Event
			want  record
		}{
			{
				name:  "a PR opened links the PR",
				event: reconcile.Event{Kind: "pr_opened", Detail: "PR #12 https://github.com/o/r/pull/12"},
				want:  record{Verb: "opened", Arg: "PR #12", Href: "https://github.com/o/r/pull/12"},
			},
			{
				name:  "a launch names the worktree",
				event: reconcile.Event{Kind: "run_launched", Detail: "spawned pid 7 in /w/cc-1 from 0123456789"},
				want:  record{Verb: "launched", Arg: "in /w/cc-1 from base @ 0123456"},
			},
			{
				name:  "a push names the tip and base",
				event: reconcile.Event{Kind: "pushed", Detail: "pushed abc to origin/main"},
				want:  record{Verb: "pushed", Arg: "abc to origin/main"},
			},
			{
				name:  "a disposed run says it finished",
				event: reconcile.Event{Kind: "run_disposed", Detail: "push"},
				want:  record{Verb: "agent run finished", Arg: "push"},
			},
			{
				name:  "checks landed split into result and check name",
				event: reconcile.Event{Kind: "checks_landed", Detail: "Unit tests (go) passed"},
				want:  record{Verb: "passed", Arg: "Unit tests (go)"},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				line := transcripts.LineOf(transcripts.RecordOf(tt.event))
				got := record{Verb: line.Verb, Arg: line.Arg, Href: line.Href}
				if diff := cmp.Diff(tt.want, got); diff != "" {
					t.Errorf("LineOf(RecordOf(%s)) mismatch (-want +got):\n%s", tt.event.Kind, diff)
				}
			})
		}
	})

	t.Run("prose", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name string
			text string
			want []transcripts.ProseBlock
		}{
			{
				name: "paragraphs, headings and lists",
				text: "Implemented **it** with `Parse`.\nStill one paragraph.\n\n## Checks\n- `go test`\n- golden",
				want: []transcripts.ProseBlock{
					{Items: [][]transcripts.ProseSpan{{
						{Text: "Implemented "}, {Text: "it", Strong: true}, {Text: " with "}, {Text: "Parse", Code: true},
						{Text: ". Still one paragraph."},
					}}},
					{Items: [][]transcripts.ProseSpan{{{Text: "Checks", Strong: true}}}},
					{List: true, Items: [][]transcripts.ProseSpan{{{Text: "go test", Code: true}}, {{Text: "golden"}}}},
				},
			},
			{
				name: "an unmatched delimiter stays text",
				text: "a ` b ** c",
				want: []transcripts.ProseBlock{{Items: [][]transcripts.ProseSpan{{{Text: "a `"}, {Text: " b **"}, {Text: " c"}}}}},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				got := transcripts.LineOf(harness.Event{Kind: harness.EventSay, Detail: tt.text}).Blocks
				if diff := cmp.Diff(tt.want, got); diff != "" {
					t.Errorf("LineOf(say %q).Blocks mismatch (-want +got):\n%s", tt.text, diff)
				}
			})
		}
	})
}
