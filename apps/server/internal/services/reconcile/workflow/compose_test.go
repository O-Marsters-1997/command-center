package workflow_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func TestCompose(t *testing.T) {
	t.Parallel()

	t.Run("implements the ticket", func(t *testing.T) {
		t.Parallel()
		ticket := workflow.Ticket{URL: "sandbox://CC-1"}
		if got, want := workflow.Compose(ticket), "/implement sandbox://CC-1"; got != want {
			t.Errorf("Compose(%+v) = %q, want %q", ticket, got, want)
		}
	})

	t.Run("ends with the launch context", func(t *testing.T) {
		t.Parallel()
		ticket := workflow.Ticket{
			URL: "sandbox://CC-2", WorkedExampleBranch: "cc-1-first", LaunchContext: "prefer table tests",
		}
		if got := workflow.Compose(ticket); !strings.HasSuffix(got, "prefer table tests") {
			t.Errorf("Compose(%+v) = %q, want it to end with the launch context", ticket, got)
		}
	})

	t.Run("adds a worked example when the blocker branch is set", func(t *testing.T) {
		t.Parallel()
		ticket := workflow.Ticket{URL: "sandbox://CC-2", WorkedExampleBranch: "cc-1-first"}

		got := workflow.Compose(ticket)
		if !strings.HasPrefix(got, "/implement sandbox://CC-2") {
			t.Errorf("Compose(%+v) = %q, want the implement instruction to lead", ticket, got)
		}
		for _, want := range []string{"## Worked example: cc-1-first", "git diff main...cc-1-first"} {
			if !strings.Contains(got, want) {
				t.Errorf("Compose(%+v) = %q, want it to mention %q", ticket, got, want)
			}
		}
	})
}

func TestComposeBase(t *testing.T) {
	t.Parallel()

	blocked := workflow.Ticket{URL: "sandbox://CC-2", BlockedBy: []derive.TicketURL{"sandbox://CC-1"}}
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

func TestComposeFollowUp(t *testing.T) {
	t.Parallel()

	got := workflow.ComposeFollowUp("fix the flaky assertion in TestThing")
	for _, want := range []string{"Do not push", "git log -5", "fix the flaky assertion in TestThing"} {
		if !strings.Contains(got, want) {
			t.Errorf("ComposeFollowUp(text) = %q, want it to mention %q", got, want)
		}
	}
	if strings.Contains(got, "SKILL.md") {
		t.Errorf("ComposeFollowUp = %q, want it to name no skill file", got)
	}
	if strings.Contains(got, "/implement") {
		t.Errorf("ComposeFollowUp(text) = %q, want no implement instruction", got)
	}
}

func TestComposeCILog(t *testing.T) {
	t.Parallel()

	t.Run("keeps the last 200 lines under the check's name", func(t *testing.T) {
		t.Parallel()
		var lines []string
		for i := 1; i <= 250; i++ {
			lines = append(lines, fmt.Sprintf("line%d", i))
		}
		got := workflow.ComposeCILog("Tests", strings.Join(lines, "\n")+"\n")
		for _, want := range []string{"Tests", "line51\n", "line250\n```"} {
			if !strings.Contains(got, want) {
				t.Errorf("ComposeCILog(Tests, log) = %q, want it to mention %q", got, want)
			}
		}
		if strings.Contains(got, "line50\n") {
			t.Errorf("ComposeCILog(Tests, log) keeps line50, want only the last 200 lines")
		}
	})

	t.Run("says the log was unavailable", func(t *testing.T) {
		t.Parallel()
		got := workflow.ComposeCILogUnavailable("Tests")
		for _, want := range []string{"Tests", "could not be retrieved", "unverified"} {
			if !strings.Contains(got, want) {
				t.Errorf("ComposeCILogUnavailable(Tests) = %q, want it to mention %q", got, want)
			}
		}
	})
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

func TestHash(t *testing.T) {
	t.Parallel()

	t.Run("is stable and non-empty", func(t *testing.T) {
		t.Parallel()
		first, again := workflow.Hash("/implement sandbox://CC-1"), workflow.Hash("/implement sandbox://CC-1")
		if first != again || first == "" {
			t.Errorf("Hash(same input) = %q then %q, want one non-empty value", first, again)
		}
	})

	t.Run("changes with the input", func(t *testing.T) {
		t.Parallel()
		if a, b := workflow.Hash("/implement sandbox://CC-1"), workflow.Hash("/implement sandbox://CC-2"); a == b {
			t.Errorf("Hash(CC-1) = Hash(CC-2) = %q, want them to differ", a)
		}
	})

	t.Run("changes when a worked example is composed in", func(t *testing.T) {
		t.Parallel()
		ticket := workflow.Ticket{URL: "sandbox://CC-2"}
		without := workflow.Hash(workflow.Compose(ticket))
		ticket.WorkedExampleBranch = "cc-1-first"
		if with := workflow.Hash(workflow.Compose(ticket)); with == without {
			t.Errorf("Hash(Compose with worked example) = %q, want it to differ from %q", with, without)
		}
	})
}
