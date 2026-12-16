package client

import (
	"fmt"
	"slices"

	"github.com/invopop/jsonschema"

	factoryderive "github.com/O-Marsters-1997/command-center/apps/server/internal/services/factory/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

var schemas = map[string]any{
	"status":               view.Status{},
	"inbox":                view.Inbox{},
	"ticket":               view.ClientTicket{},
	"transcript":           view.Transcript{},
	"trace":                TraceOutput{},
	"verb":                 view.Queued{},
	"wait":                 view.IntentWait{},
	"launch":               view.Queued{},
	"repo-track":           view.Queued{},
	"feature-import":       view.Queued{},
	"undo":                 view.Queued{},
	"comments":             CommentOutput{},
	"request-changes":      view.SentRequest{},
	"launch-preview":       LaunchPreviewOutput{},
	"launch-pause":         LaunchPauseOutput{},
	"launch-resume":        LaunchPauseOutput{},
	"workflow":             factoryderive.Document{},
	"plan":                 workflow.PlanFile{},
	"plan-approve":         view.Queued{},
	"plan-request-changes": view.Queued{},
	"plan-discard":         view.Queued{},
}

// Commands lists the commands Schema answers for, sorted.
func Commands() []string {
	names := make([]string, 0, len(schemas))
	for name := range schemas {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Schema returns the JSON Schema of what the named command prints with --json.
func Schema(command string) ([]byte, error) {
	v, ok := schemas[command]
	if !ok {
		return nil, &Error{Code: ExitUsage, Message: fmt.Sprintf("no schema for %q", command)}
	}
	body, err := (&jsonschema.Reflector{}).Reflect(v).MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal %s schema: %w", command, err)
	}
	return body, nil
}
