package derive_test

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

func TestFollowUpPrompt_Compose(t *testing.T) {
	t.Parallel()

	const paragraphFor = "Address every review comment in `%s` (attached to this run). " +
		"Each entry has the file, the side and line, the diff hunk it was left on, and the comment. " +
		"For each one, make the change, or say in your final message why you did not. " +
		"Leave code the comments do not concern alone, and commit your work to this branch when you are done."
	const attachment = "/runs/7.review-comments.json"
	paragraph := fmt.Sprintf(paragraphFor, attachment)
	fresh := workflow.ComposeFollowUp

	tests := []struct {
		name string
		in   workflow.FollowUpPrompt
		want string
	}{
		{name: "note only", in: workflow.FollowUpPrompt{Message: "tidy up"}, want: fresh("tidy up")},
		{
			name: "comments only",
			in:   workflow.FollowUpPrompt{Comments: 2, Attachment: attachment},
			want: fresh("Changes requested on this branch.\n\n" + paragraph),
		},
		{
			name: "note and comments",
			in:   workflow.FollowUpPrompt{Message: " ship it ", Comments: 1, Attachment: attachment},
			want: fresh("Changes requested on this branch.\n\nship it\n\n" + paragraph),
		},
		{
			name: "resumed after a question",
			in:   workflow.FollowUpPrompt{Message: "use sqlite", Resume: option.Some(derive.OutcomeAsked)},
			want: "The owner's answer to your question:\n\nuse sqlite",
		},
		{
			name: "resumed after an interrupt",
			in:   workflow.FollowUpPrompt{Message: "stop", Resume: option.Some(derive.OutcomeContinued)},
			want: "The owner interrupted you with a message. Your last tool call may have been cut off, " +
				"so check its effect before going on:\n\nstop",
		},
		{
			name: "resumed with comments",
			in:   workflow.FollowUpPrompt{Comments: 1, Attachment: attachment, Resume: option.Some(derive.OutcomeFailed)},
			want: "The owner's follow-up instruction:\n\nChanges requested on this branch.\n\n" + paragraph,
		},
		{
			name: "with AskPath",
			in:   workflow.FollowUpPrompt{Message: "tidy up", AskPath: "/runs/7.question"},
			want: fresh("tidy up") + workflow.ComposeAsking("/runs/7.question"),
		},
		{
			name: "run id placeholder in the attachment path",
			in: workflow.FollowUpPrompt{
				Comments: 1, Attachment: "/runs/" + workflow.RunIDPlaceholder + "." + derive.ReviewAttachmentName,
			},
			want: fresh("Changes requested on this branch.\n\n" +
				fmt.Sprintf(paragraphFor, "/runs/<run id>.review-comments.json")),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, tt.in.Compose()); diff != "" {
				t.Errorf("Compose() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
