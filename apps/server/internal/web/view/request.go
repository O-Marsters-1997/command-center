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

	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
)

type RequestChanges struct {
	SessionPath string             `json:"session_path"`
	Tip         derive.SHA         `json:"tip"`
	Note        string             `json:"note"`
	Preview     PreviewParts       `json:"preview"`
	Comments    []PendingComment   `json:"comments"`   // sorted by path, then line
	Attachment  string             `json:"attachment"` // the review-comments.json the agent receives
	Models      []string           `json:"models"`
	Model       string             `json:"model"` // config.AgentModel unless chosen
	Efforts     []reconcile.Effort `json:"efforts"`
	Effort      reconcile.Effort   `json:"effort"` // "" is the default effort
	CanSend     bool               `json:"can_send"`
	Why         string             `json:"why"` // shown beside a disabled send
}

func NewRequestChanges(
	sessionPath string, tip derive.SHA, offered bool, reason derive.Reason, note string,
	comments []derive.ReviewComment, defaults settings.FollowUp,
) RequestChanges {
	note = strings.TrimSpace(note)
	ordered := slices.Clone(comments)
	slices.SortStableFunc(ordered, func(a, b derive.ReviewComment) int {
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
		Comments:    sorted,
		Models:      []string{},
		Model:       defaults.Model,
		Efforts:     []reconcile.Effort{},
		Effort:      defaults.Effort,
	}
	if defaults.Model != "" {
		r.Models, r.Efforts = config.AgentModels(), reconcile.AllEfforts()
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
	ID                   int64 `json:"id"`
	derive.ReviewComment `tstype:",extends"`
}

func attachmentJSON(comments []derive.ReviewComment) string {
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
	in := reconcile.Input{Kind: reconcile.InputMessage, Message: r.Note}
	if len(r.Comments) > 0 {
		in.Kind = reconcile.InputReviewComments
		in.Attachment = option.Some(reconcile.RunIDPlaceholder + "." + derive.ReviewAttachmentName)
	}
	if r.Note == "" {
		return PreviewParts{Before: in.Section()}
	}
	const slot = "\x00note\x00"
	marked := in
	marked.Message = slot
	before, after, found := strings.Cut(marked.Section(), slot)
	if !found {
		return PreviewParts{Before: in.Section()}
	}
	return PreviewParts{Before: before, Note: r.Note, After: after}
}

func (r RequestChanges) Sent(model string, effort reconcile.Effort) SentRequest {
	meta := r.attached()
	if model != "" {
		meta += " · " + model + " · " + cmp.Or(string(effort), "default effort")
	}
	return SentRequest{SessionPath: r.SessionPath, Comments: r.Comments, Meta: meta}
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
	entry, ok := board.snap.Entry(derive.TicketURL(row.URL))
	if !ok {
		return RequestChanges{}, ErrSessionNotFound
	}
	comments, err := r.review.Comments(ctx, row.URL)
	if err != nil {
		return RequestChanges{}, fmt.Errorf("load review comments: %w", err)
	}
	tip := board.in.Obs.LocalTips[entry.Ticket.Ref()]
	offered := slices.Contains(derive.Verbs(entry.State), derive.VerbFollowUp)
	follow, err := r.FollowUpDefaults(ctx, entry)
	if err != nil {
		return RequestChanges{}, err
	}
	return NewRequestChanges(ref.Path(), tip, offered, entry.Reason, note, comments, follow), nil
}
