package view

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/internal/config"
	"github.com/O-Marsters-1997/command-center/internal/plan"
)

type RequestChanges struct {
	SessionPath string              `json:"session_path"`
	Tip         plan.SHA            `json:"tip"`
	Note        string              `json:"note"`
	Prompt      plan.FollowUpPrompt `json:"prompt"`
	Preview     PreviewParts        `json:"preview"`
	Comments    []PendingComment    `json:"comments"`   // sorted by path, then line
	Attachment  string              `json:"attachment"` // the review-comments.json the agent receives
	Models      []string            `json:"models"`
	Model       string              `json:"model"` // config.AgentModel unless chosen
	Efforts     []plan.Effort       `json:"efforts"`
	Effort      plan.Effort         `json:"effort"` // "" is the default effort
	CanSend     bool                `json:"can_send"`
	Why         string              `json:"why"` // shown beside a disabled send
}

func NewRequestChanges(
	sessionPath string, tip plan.SHA, offered bool, reason plan.Reason, note string, comments []plan.ReviewComment,
) RequestChanges {
	note = strings.TrimSpace(note)
	ordered := slices.Clone(comments)
	slices.SortStableFunc(ordered, func(a, b plan.ReviewComment) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
	sorted := make([]PendingComment, len(ordered))
	for i, c := range ordered {
		sorted[i] = PendingComment{ID: c.ID, ReviewComment: c}
	}
	r := RequestChanges{
		SessionPath: sessionPath,
		Tip:         tip,
		Note:        note,
		Prompt: plan.FollowUpPrompt{
			Message:    note,
			Comments:   len(sorted),
			Attachment: plan.RunIDPlaceholder + "." + plan.ReviewAttachmentName,
		},
		Comments: sorted,
		Models:   config.AgentModels(),
		Model:    config.AgentModel,
		Efforts:  plan.AllEfforts(),
	}
	r.Preview = r.preview()
	r.Attachment = attachmentJSON(ordered)
	switch {
	case !offered:
		r.Why = string(reason)
	case note == "" && len(sorted) == 0:
		r.Why = "Write what to change, or comment on the diff first."
	default:
		r.CanSend = true
	}
	return r
}

type PendingComment struct {
	ID                 int64 `json:"id"`
	plan.ReviewComment `tstype:",extends"`
}

func attachmentJSON(comments []plan.ReviewComment) string {
	if len(comments) == 0 {
		return "[]"
	}
	raw, err := json.MarshalIndent(comments, "", "  ")
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func (r RequestChanges) attached() string {
	return countNoun(len(r.Comments), "comment", "comments")
}

func countNoun(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

type PreviewParts struct {
	Before string `json:"before"`
	Note   string `json:"note"`
	After  string `json:"after"`
}

func (r RequestChanges) preview() PreviewParts {
	if r.Note == "" {
		return PreviewParts{Before: r.Prompt.Compose()}
	}
	const slot = "\x00note\x00"
	marked := r.Prompt
	marked.Message = slot
	before, after, found := strings.Cut(marked.Compose(), slot)
	if !found {
		return PreviewParts{Before: r.Prompt.Compose()}
	}
	return PreviewParts{Before: before, Note: r.Note, After: after}
}

func (r RequestChanges) Sent(model string, effort plan.Effort) SentRequest {
	effortLabel := string(effort)
	if effortLabel == "" {
		effortLabel = "default effort"
	}
	return SentRequest{
		SessionPath: r.SessionPath, Comments: r.Comments,
		Meta: r.attached() + " · " + model + " · " + effortLabel,
	}
}

type SentRequest struct {
	SessionPath string           `json:"session_path"`
	Comments    []PendingComment `json:"comments"`
	Meta        string           `json:"meta"`
}

func (r *Reader) RequestChanges(
	ctx context.Context, now time.Time, ref SessionRef, note string,
) (RequestChanges, error) {
	board, row, err := r.sessionRow(ctx, now, ref)
	if err != nil {
		return RequestChanges{}, err
	}
	entry, ok := board.snap.Entry(plan.TicketURL(row.URL))
	if !ok {
		return RequestChanges{}, ErrSessionNotFound
	}
	comments, err := r.store.ReviewComments(ctx, plan.TicketURL(row.URL))
	if err != nil {
		return RequestChanges{}, fmt.Errorf("load review comments: %w", err)
	}
	tip := board.in.Obs.LocalTips[entry.Ticket.Ref()]
	offered := slices.Contains(plan.Verbs(entry.State), plan.VerbFollowUp)
	return NewRequestChanges(ref.Path(), tip, offered, entry.Reason, note, comments), nil
}
