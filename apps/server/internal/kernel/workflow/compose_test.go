package workflow_test

import (
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
)

func TestComposeBase(t *testing.T) {
	t.Parallel()

	blocked := workflow.Ticket{URL: "sandbox://CC-2", BlockedBy: []kernel.TicketURL{"sandbox://CC-1"}}
	tests := []struct {
		name    string
		ticket  workflow.Ticket
		base    string
		merged  bool
		want    []string
		notWant []string
	}{
		{
			name: "no blockers names only the base", ticket: workflow.Ticket{URL: "sandbox://CC-1"}, base: "main",
			want: []string{"`origin/main`"}, notWant: []string{"blocking"},
		},
		{
			name: "merged blockers are on the base", ticket: blocked, base: "main", merged: true,
			want: []string{"`origin/main`", "has merged", "Do not ask whether to stack"},
		},
		{
			name: "stacked on an open blocker names its branch", ticket: blocked, base: "cc-1-first",
			want: []string{"`origin/cc-1-first`", "blocking ticket's branch"}, notWant: []string{"has merged"},
		},
		{
			name: "an open blocker off main claims nothing", ticket: blocked, base: "main",
			want: []string{"`origin/main`"}, notWant: []string{"blocking", "has merged"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := workflow.ComposeBase(tt.ticket, tt.base, tt.merged)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("ComposeBase(%q, %t) = %q, want it to contain %q", tt.base, tt.merged, got, w)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(got, w) {
					t.Errorf("ComposeBase(%q, %t) = %q, want it not to contain %q", tt.base, tt.merged, got, w)
				}
			}
		})
	}
}

func TestInput_Section(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   workflow.Input
		want string
	}{
		{"message", workflow.Input{Kind: workflow.InputMessage, Message: "use a map"}, "use a map"},
		{"review comments", workflow.Input{
			Kind: workflow.InputReviewComments, Attachment: option.Some("/runs/1.review.json"),
		}, "/runs/1.review.json"},
		{"ci log", workflow.Input{Kind: workflow.InputCILog, CILog: option.Some("boom")}, "boom"},
		{"conflict", workflow.Input{
			Kind:     workflow.InputConflict,
			Conflict: option.Some(workflow.Conflict{Paths: []string{"a.go", "b.go"}}),
		}, "- a.go\n- b.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.in.Section(); !strings.Contains(got, tt.want) {
				t.Errorf("Section() = %q, want it to mention %q", got, tt.want)
			}
		})
	}
	if got := (workflow.Input{}).Section(); got != "" {
		t.Errorf("Section() with no input = %q, want empty", got)
	}
}
