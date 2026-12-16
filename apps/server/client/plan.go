package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

type PlanOutput struct {
	ID      int64  `json:"id"`
	Feature string `json:"feature"`
	Version int    `json:"version"`
}

type planRequest struct {
	Feature  string `json:"feature"`
	SpecRef  string `json:"spec_ref"`
	Spec     string `json:"spec"`
	Workflow string `json:"workflow,omitempty"`
}

const maxSpecBytes = 1 << 20

func ReadSpec(ctx context.Context, ref string) (string, error) {
	if !strings.HasPrefix(ref, "https://") && !strings.HasPrefix(ref, "http://") {
		body, err := os.ReadFile(ref)
		if err != nil {
			return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("read spec: %v", err)}
		}
		return string(body), nil
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ref, nil)
	if err != nil {
		return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("build spec request: %v", err)}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("fetch spec: %v", err)}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("fetch spec: %s answered %s", ref, resp.Status)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSpecBytes+1))
	if err != nil {
		return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("read spec from %s: %v", ref, err)}
	}
	if len(body) > maxSpecBytes {
		return "", &Error{Code: ExitUsage, Message: fmt.Sprintf("spec at %s is over %d bytes", ref, maxSpecBytes)}
	}
	return string(body), nil
}

func (c *Client) PlanVerb(ctx context.Context, feature, action, note string) (view.Queued, error) {
	return c.postQueued(ctx, "/api/plans/"+url.PathEscape(feature)+"/"+action, url.Values{"note": {note}})
}

func (c *Client) StartPlan(ctx context.Context, feature, specRef, workflow string) (PlanOutput, error) {
	spec, err := ReadSpec(ctx, specRef)
	if err != nil {
		return PlanOutput{}, err
	}
	payload, err := json.Marshal(planRequest{Feature: feature, SpecRef: specRef, Spec: spec, Workflow: workflow})
	if err != nil {
		return PlanOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("encode plan request: %v", err)}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/plans", bytes.NewReader(payload))
	if err != nil {
		return PlanOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	req.Header.Set("Content-Type", "application/json")
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return PlanOutput{}, err
	}
	if status != http.StatusOK {
		return PlanOutput{}, refused(status, body)
	}
	var out PlanOutput
	if err := json.Unmarshal(body, &out); err != nil {
		return PlanOutput{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode plan: %v", err)}
	}
	return out, nil
}
