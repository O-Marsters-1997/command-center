package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory"
)

const maxWorkflowBytes = 4 << 20

type workflowResponse struct {
	Name     string `json:"name"`
	Revision int    `json:"revision"`
	Hash     string `json:"hash"`
	Changed  bool   `json:"changed"`
}

func (s *Server) handleWorkflowApply(w http.ResponseWriter, r *http.Request) error {
	var in factory.ApplyInput
	if err := json.NewDecoder(io.LimitReader(r.Body, maxWorkflowBytes)).Decode(&in); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "decode workflow: %v", err)
	}
	applied, err := s.factory.Apply(r.Context(), in)
	if err != nil {
		return handlers.Errorf(http.StatusBadRequest, "%v", err)
	}
	all, err := s.factory.List(r.Context())
	if err != nil {
		return fmt.Errorf("list workflows: %w", err)
	}
	out := workflowResponse{Name: applied.Name, Revision: applied.Revision, Changed: applied.Changed}
	for _, wf := range all {
		if wf.Ref.Name == applied.Name {
			out.Hash = wf.Hash
		}
	}
	return writeJSON(w, out)
}

func (s *Server) handleWorkflowList(w http.ResponseWriter, r *http.Request) error {
	all, err := s.factory.List(r.Context())
	if err != nil {
		return fmt.Errorf("list workflows: %w", err)
	}
	out := struct {
		Workflows []workflowResponse `json:"workflows"`
	}{Workflows: make([]workflowResponse, len(all))}
	for i, wf := range all {
		out.Workflows[i] = workflowResponse{Name: wf.Ref.Name, Revision: wf.Ref.Revision, Hash: wf.Hash}
	}
	return writeJSON(w, out)
}

func (s *Server) handleBind(w http.ResponseWriter, r *http.Request) error {
	in, err := s.decodeBinding(r)
	if err != nil {
		return err
	}
	if err := s.factory.Bind(r.Context(), in); err != nil {
		return fmt.Errorf("bind: %w", err)
	}
	return writeJSON(w, in)
}

func (s *Server) handleUnbind(w http.ResponseWriter, r *http.Request) error {
	in, err := s.decodeBinding(r)
	if err != nil {
		return err
	}
	if err := s.factory.Unbind(r.Context(), in.Level, in.Target); err != nil {
		return fmt.Errorf("unbind: %w", err)
	}
	return writeJSON(w, in)
}

func (s *Server) decodeBinding(r *http.Request) (factory.Binding, error) {
	var in factory.Binding
	if s.factory == nil {
		return in, apperr.Unavailable("workflow factory is not configured")
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxWorkflowBytes)).Decode(&in); err != nil {
		return in, handlers.Errorf(http.StatusBadRequest, "decode binding: %w", err)
	}
	return in, nil
}
