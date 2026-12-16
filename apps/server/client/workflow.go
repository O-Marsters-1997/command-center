package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
)

type WorkflowOutput struct {
	Name     string `json:"name"`
	Revision int    `json:"revision"`
	Hash     string `json:"hash"`
	Changed  bool   `json:"changed"`
}

type WorkflowListOutput struct {
	Workflows []WorkflowOutput `json:"workflows"`
}

func ReadWorkflowDir(dir string) ([]factory.ApplyInput, error) {
	var docs [][]byte
	prompts := map[string][]byte{}
	root := filepath.Clean(dir)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read workflow file: %w", err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return fmt.Errorf("relativise workflow path: %w", err)
		}
		rel = filepath.ToSlash(rel)
		prompts[rel] = body
		if ext := filepath.Ext(rel); !strings.Contains(rel, "/") && (ext == ".yaml" || ext == ".yml") {
			docs = append(docs, body)
		}
		return nil
	})
	if err != nil {
		return nil, &Error{Code: ExitUsage, Message: fmt.Sprintf("read %s: %v", dir, err)}
	}
	if len(docs) == 0 {
		return nil, &Error{Code: ExitUsage, Message: dir + " holds no .yaml workflow document"}
	}
	out := make([]factory.ApplyInput, len(docs))
	for i, doc := range docs {
		out[i] = factory.ApplyInput{Document: doc, Prompts: prompts}
	}
	return out, nil
}

func (c *Client) ApplyWorkflow(ctx context.Context, in factory.ApplyInput) (WorkflowOutput, error) {
	payload, err := json.Marshal(in)
	if err != nil {
		return WorkflowOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("encode workflow: %v", err)}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/workflows", bytes.NewReader(payload))
	if err != nil {
		return WorkflowOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	req.Header.Set("Content-Type", "application/json")
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return WorkflowOutput{}, err
	}
	if status != http.StatusOK {
		return WorkflowOutput{}, refused(status, body)
	}
	var out WorkflowOutput
	if err := json.Unmarshal(body, &out); err != nil {
		return WorkflowOutput{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode workflow: %v", err)}
	}
	return out, nil
}

type WorkflowPreviewOutput struct {
	URL string `json:"url"`
}

func (c *Client) PreviewWorkflow(ctx context.Context, in factory.ApplyInput) (WorkflowPreviewOutput, error) {
	payload, err := json.Marshal(in)
	if err != nil {
		return WorkflowPreviewOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("encode workflow: %v", err)}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/workflows/preview", bytes.NewReader(payload))
	if err != nil {
		return WorkflowPreviewOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	req.Header.Set("Content-Type", "application/json")
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return WorkflowPreviewOutput{}, err
	}
	if status != http.StatusOK {
		return WorkflowPreviewOutput{}, refused(status, body)
	}
	var out struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return WorkflowPreviewOutput{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode workflow preview: %v", err)}
	}
	return WorkflowPreviewOutput{URL: c.Base + out.Path}, nil
}

type BindingOutput struct {
	Level    string `json:"level"`
	Target   string `json:"target"`
	Workflow string `json:"workflow"`
}

func (c *Client) Bind(ctx context.Context, in BindingOutput) (BindingOutput, error) {
	return c.postBinding(ctx, "/api/bindings", in)
}

func (c *Client) Unbind(ctx context.Context, in BindingOutput) (BindingOutput, error) {
	return c.postBinding(ctx, "/api/bindings/delete", in)
}

func (c *Client) postBinding(ctx context.Context, path string, in BindingOutput) (BindingOutput, error) {
	payload, err := json.Marshal(in)
	if err != nil {
		return BindingOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("encode binding: %v", err)}
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+path, bytes.NewReader(payload))
	if err != nil {
		return BindingOutput{}, &Error{Code: ExitUsage, Message: fmt.Sprintf("build request: %v", err)}
	}
	req.Header.Set("Content-Type", "application/json")
	status, body, err := c.send(http.DefaultClient, req)
	if err != nil {
		return BindingOutput{}, err
	}
	if status != http.StatusOK {
		return BindingOutput{}, refused(status, body)
	}
	var out BindingOutput
	if err := json.Unmarshal(body, &out); err != nil {
		return BindingOutput{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode binding: %v", err)}
	}
	return out, nil
}

func (c *Client) Workflows(ctx context.Context) (WorkflowListOutput, error) {
	body, err := c.get(ctx, "/api/workflows", nil)
	if err != nil {
		return WorkflowListOutput{}, err
	}
	var out WorkflowListOutput
	if err := json.Unmarshal(body, &out); err != nil {
		return WorkflowListOutput{}, &Error{Code: ExitRefused, Message: fmt.Sprintf("decode workflows: %v", err)}
	}
	return out, nil
}
