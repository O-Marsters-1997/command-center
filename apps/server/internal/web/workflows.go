package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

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

type bindingRequest struct {
	Level    string `json:"level"`
	Target   string `json:"target"`
	Workflow string `json:"workflow"`
}

func (s *Server) handleBind(w http.ResponseWriter, r *http.Request) error {
	var in bindingRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, maxWorkflowBytes)).Decode(&in); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "decode binding: %v", err)
	}
	b := factory.Binding{Level: factory.Level(in.Level), Target: in.Target, Workflow: in.Workflow}
	if err := s.factory.Bind(r.Context(), b); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "%v", err)
	}
	return writeJSON(w, in)
}

func (s *Server) handleUnbind(w http.ResponseWriter, r *http.Request) error {
	var in bindingRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, maxWorkflowBytes)).Decode(&in); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "decode binding: %v", err)
	}
	if err := s.factory.Unbind(r.Context(), factory.Level(in.Level), in.Target); err != nil {
		return handlers.Errorf(http.StatusBadRequest, "%v", err)
	}
	return writeJSON(w, in)
}
