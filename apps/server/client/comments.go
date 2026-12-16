package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

type CommentOutput struct {
	ID      int64  `json:"id"`
	Ticket  string `json:"ticket"`
	Tip     string `json:"tip"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Side    string `json:"side"`
	Body    string `json:"body"`
	Deleted bool   `json:"deleted"`
}

type LaunchPreviewOutput struct {
	Feature  string                `json:"feature"`
	Workflow string                `json:"workflow"`
	Revision int                   `json:"revision"`
	ReadyNow []LaunchPreviewTicket `json:"ready_now"`
	OnUnlock []LaunchPreviewTicket `json:"on_unlock"`
	Refusal  *string               `json:"refusal,omitempty"`
}

type LaunchPreviewTicket struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

var sessionRefPattern = regexp.MustCompile(
	`^(?:https://github\.com/)?([^/#\s]+)/([^/#\s]+?)(?:#|/issues/|/pull/)(\d+)$`,
)

func sessionPath(ref string) (string, error) {
	m := sessionRefPattern.FindStringSubmatch(ref)
	if m == nil {
		return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("%q is not <owner/repo#n> or an issue url", ref)}
	}
	return "/api/s/" + url.PathEscape(m[1]) + "/" + url.PathEscape(m[2]) + "/" + m[3], nil
}

func decodeComment(body json.RawMessage, ticket string) (CommentOutput, error) {
	var out CommentOutput
	if err := json.Unmarshal(body, &out); err != nil {
		return CommentOutput{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode comment: %v", err)}
	}
	if out.Ticket == "" {
		out.Ticket = ticket
	}
	return out, nil
}

func (c *Client) AddComment(ctx context.Context, ref, path string, line int, side, body string) (CommentOutput, error) {
	base, err := sessionPath(ref)
	if err != nil {
		return CommentOutput{}, err
	}
	form := url.Values{"path": {path}, "line": {strconv.Itoa(line)}, "side": {side}, "body": {body}}
	raw, err := c.postForm(ctx, base+"/changes/comments", form)
	if err != nil {
		return CommentOutput{}, err
	}
	return decodeComment(raw, ref)
}

func (c *Client) EditComment(ctx context.Context, id int64, body string) (CommentOutput, error) {
	return c.commentVerb(ctx, id, "", url.Values{"body": {body}})
}

func (c *Client) DeleteComment(ctx context.Context, id int64) (CommentOutput, error) {
	return c.commentVerb(ctx, id, "/delete", nil)
}

func (c *Client) RestoreComment(ctx context.Context, id int64) (CommentOutput, error) {
	return c.commentVerb(ctx, id, "/restore", nil)
}

func (c *Client) commentVerb(ctx context.Context, id int64, suffix string, form url.Values) (CommentOutput, error) {
	raw, err := c.postForm(ctx, "/api/comments/"+strconv.FormatInt(id, 10)+suffix, form)
	if err != nil {
		return CommentOutput{}, err
	}
	return decodeComment(raw, "")
}

func (c *Client) RequestChanges(ctx context.Context, ref, note string) (json.RawMessage, error) {
	base, err := sessionPath(ref)
	if err != nil {
		return nil, err
	}
	return c.postForm(ctx, base+"/changes/request", url.Values{"note": {note}})
}

func (c *Client) Undo(ctx context.Context, intent int64) (view.Queued, error) {
	return c.postQueued(ctx, "/api/intents/"+strconv.FormatInt(intent, 10)+"/undo", nil)
}

func (c *Client) LaunchPreview(ctx context.Context, feature, workflow string) (json.RawMessage, error) {
	return c.get(ctx, "/api/launch/feature-preview", url.Values{"feature": {feature}, "workflow": {workflow}})
}
