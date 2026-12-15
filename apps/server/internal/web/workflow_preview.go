package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

const workflowPreviewTTL = 15 * time.Minute

type storedPreview struct {
	page    view.WorkflowPreview
	expires time.Time
}

type workflowPreviews struct {
	mu    sync.Mutex
	items map[string]storedPreview
}

func (p *workflowPreviews) put(page view.WorkflowPreview, now time.Time) (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate preview token: %w", err)
	}
	token := hex.EncodeToString(raw)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.items == nil {
		p.items = map[string]storedPreview{}
	}
	for k, v := range p.items {
		if now.After(v.expires) {
			delete(p.items, k)
		}
	}
	p.items[token] = storedPreview{page: page, expires: now.Add(workflowPreviewTTL)}
	return token, nil
}

func (p *workflowPreviews) get(token string, now time.Time) (view.WorkflowPreview, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	v, ok := p.items[token]
	if !ok || now.After(v.expires) {
		return view.WorkflowPreview{}, false
	}
	return v.page, true
}

func (s *Server) handleWorkflowPreview(w http.ResponseWriter, r *http.Request) error {
	var in factory.ApplyInput
	if err := json.NewDecoder(io.LimitReader(r.Body, maxWorkflowBytes)).Decode(&in); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "decode workflow: %v", err)
	}
	previewed, err := s.factory.Preview(r.Context(), in)
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "%v", err)
	}
	token, err := s.previews.put(view.NewWorkflowPreview(previewed), s.clock.Now())
	if err != nil {
		return err
	}
	return writeJSON(w, struct {
		Path string `json:"path"`
	}{Path: "/workflows/preview/" + token})
}

func (s *Server) handleWorkflowPreviewPage(w http.ResponseWriter, r *http.Request) error {
	page, ok := s.previews.get(r.PathValue("token"), s.clock.Now())
	if !ok {
		return handlers.Errorf(http.StatusNotFound, "workflow preview expired or unknown")
	}
	return writeJSON(w, page)
}
