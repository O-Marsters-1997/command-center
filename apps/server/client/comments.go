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

func decodeComment(body json.RawMessage, ticket string) (view.ClientComment, error) {
	var out view.ClientComment
	if err := json.Unmarshal(body, &out); err != nil {
		return view.ClientComment{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode comment: %v", err)}
	}
	if out.Ticket == "" {
		out.Ticket = ticket
	}
	return out, nil
}

func (c *Client) AddComment(
	ctx context.Context, ref, path string, line int, side, body string,
) (view.ClientComment, error) {
	base, err := sessionPath(ref)
	if err != nil {
		return view.ClientComment{}, err
	}
	form := url.Values{"path": {path}, "line": {strconv.Itoa(line)}, "side": {side}, "body": {body}}
	raw, err := c.postForm(ctx, base+"/changes/comments", form)
	if err != nil {
		return view.ClientComment{}, err
	}
	return decodeComment(raw, ref)
}

func (c *Client) EditComment(ctx context.Context, id int64, body string) (view.ClientComment, error) {
	return c.commentVerb(ctx, id, "", url.Values{"body": {body}})
}

func (c *Client) DeleteComment(ctx context.Context, id int64) (view.ClientComment, error) {
	return c.commentVerb(ctx, id, "/delete", nil)
}

func (c *Client) RestoreComment(ctx context.Context, id int64) (view.ClientComment, error) {
	return c.commentVerb(ctx, id, "/restore", nil)
}

func (c *Client) commentVerb(
	ctx context.Context, id int64, suffix string, form url.Values,
) (view.ClientComment, error) {
	raw, err := c.postForm(ctx, "/api/comments/"+strconv.FormatInt(id, 10)+suffix, form)
	if err != nil {
		return view.ClientComment{}, err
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

func (c *Client) LaunchPreview(ctx context.Context, feature string) (json.RawMessage, error) {
	return c.get(ctx, "/api/launch/feature-preview", url.Values{"feature": {feature}})
}
