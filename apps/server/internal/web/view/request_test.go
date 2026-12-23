package view_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestNewRequestChanges(t *testing.T) {
	t.Parallel()
	defaults := settings.FollowUp{Model: config.AgentModel}
	comments := []derive.ReviewComment{
		{Path: "b.go", Line: 2, Body: "b2"},
		{Path: "a.go", Line: 9, Body: "a9"},
		{Path: "a.go", Line: 3, Body: "a3"},
	}

	t.Run("the composer starts on the owner's defaults", func(t *testing.T) {
		t.Parallel()
		got := view.NewRequestChanges("/s/o/n/1", "0123456789", true, "", "", comments,
			settings.FollowUp{Model: "opus", Effort: workflow.EffortMedium})
		if got.Model != "opus" || got.Effort != workflow.EffortMedium {
			t.Errorf("Model, Effort = %q, %q, want opus, medium", got.Model, got.Effort)
		}
	})

	t.Run("zero defaults offer no model or effort", func(t *testing.T) {
		t.Parallel()
		got := view.NewRequestChanges("/s/o/n/1", "0123456789", true, "", "x", nil, settings.FollowUp{})
		if len(got.Models) != 0 || len(got.Efforts) != 0 {
			t.Errorf("Models, Efforts = %v, %v, want none", got.Models, got.Efforts)
		}
		if meta := got.Sent("", "").Meta; meta != "0 comments" {
			t.Errorf("Sent().Meta = %q, want the comment count alone", meta)
		}
	})

	t.Run("sorts comments by path then line", func(t *testing.T) {
		t.Parallel()
		got := view.NewRequestChanges("/s/o/n/1", "0123456789", true, "", "", comments, defaults)
		var order []string
		for _, c := range got.Comments {
			order = append(order, c.Body)
		}
		if diff := cmp.Diff([]string{"a3", "a9", "b2"}, order); diff != "" {
			t.Errorf("Comments order mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("the preview is the composed follow-up with the owner's text marked", func(t *testing.T) {
		t.Parallel()
		got := view.NewRequestChanges("/s/o/n/1", "0123456789", true, "", "  mind the API ", comments, defaults)
		want := workflow.Input{
			Kind: workflow.InputReviewComments, Message: "mind the API",
			Attachment: option.Some(workflow.RunIDPlaceholder + "." + derive.ReviewAttachmentName),
		}.Section()
		parts := got.Preview
		if joined := parts.Before + parts.Note + parts.After; joined != want {
			t.Errorf("Preview joined = %q, want Section() = %q", joined, want)
		}
		if parts.Note != "mind the API" {
			t.Errorf("Preview note = %q, want %q", parts.Note, "mind the API")
		}
	})

	t.Run("a note that repeats the boilerplate is marked in its own slot", func(t *testing.T) {
		t.Parallel()
		got := view.NewRequestChanges("/s/o/n/1", "0123456789", true, "", "branch", comments, defaults).Preview
		inSlot := strings.HasSuffix(got.Before, "## Review comments\n\n") &&
			strings.HasPrefix(got.After, "\n\nThe comments are attached")
		if !inSlot {
			t.Errorf("Preview() = %+v, want the note between the heading and the attachment text", got)
		}
	})

	t.Run("send is allowed only with text or comments and where follow-up is offered", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name     string
			offered  bool
			note     string
			comments []derive.ReviewComment
			want     bool
			why      string
		}{
			{name: "nothing to send", offered: true, want: false, why: "Write what to change, or comment on the diff first."},
			{name: "note only", offered: true, note: "x", want: true},
			{name: "comments only", offered: true, comments: comments, want: true},
			{name: "not offered", offered: false, note: "x", want: false, why: "merged"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				got := view.NewRequestChanges("/s/o/n/1", "0123456789", tt.offered, "merged", tt.note, tt.comments, defaults)
				if got.CanSend != tt.want || got.Why != tt.why {
					t.Errorf("CanSend, Why = %v, %q, want %v, %q", got.CanSend, got.Why, tt.want, tt.why)
				}
			})
		}
	})
}
