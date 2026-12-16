package factory

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
)

//go:embed builtin
var builtin embed.FS

const v1Revision = 2

func builtinInputs() ([]ApplyInput, error) {
	docs, err := fs.Glob(builtin, "builtin/*.yaml")
	if err != nil {
		return nil, fmt.Errorf("list builtin workflows: %w", err)
	}
	prompts := map[string][]byte{}
	err = fs.WalkDir(builtin, "builtin", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		body, err := builtin.ReadFile(path)
		prompts[path[len("builtin/"):]] = body
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read builtin prompts: %w", err)
	}
	out := make([]ApplyInput, 0, len(docs))
	for _, p := range docs {
		body, err := builtin.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read builtin workflow %s: %w", p, err)
		}
		out = append(out, ApplyInput{Document: body, Prompts: prompts})
	}
	return out, nil
}

func Builtin() (map[string]workflow.Workflow, error) {
	inputs, err := builtinInputs()
	if err != nil {
		return nil, err
	}
	out := make(map[string]workflow.Workflow, len(inputs))
	for _, in := range inputs {
		w, err := derive.Parse(in.Document, in.Prompts)
		if err != nil {
			return nil, fmt.Errorf("parse builtin workflow: %w", err)
		}
		w.Ref.Revision = 1
		if w.Ref.Name == "v1" {
			w.Ref.Revision = v1Revision
		}
		out[w.Ref.Name] = w
	}
	return out, nil
}
