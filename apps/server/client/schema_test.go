package client_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

var update = flag.Bool("update", false, "rewrite the golden schemas")

var commandTypes = map[string]string{
	"status":               "Status",
	"inbox":                "Inbox",
	"ticket":               "ClientTicket",
	"transcript":           "Transcript",
	"trace":                "Trace",
	"verb":                 "Queued",
	"wait":                 "IntentWait",
	"launch":               "Queued",
	"repo-track":           "Queued",
	"feature-import":       "Queued",
	"undo":                 "Queued",
	"comments":             "ClientComment",
	"request-changes":      "SentRequest",
	"launch-preview":       "FeaturePreview",
	"launch-pause":         "LaunchPauseOutput",
	"launch-resume":        "LaunchPauseOutput",
	"workflow":             "Document",
	"plan":                 "PlanFile",
	"plan-approve":         "Queued",
	"plan-request-changes": "Queued",
	"plan-discard":         "Queued",
}

func TestSchema_commandTypes(t *testing.T) {
	commands := client.Commands()
	if len(commands) != len(commandTypes) {
		t.Errorf("Commands() has %d entries, commandTypes %d", len(commands), len(commandTypes))
	}
	for _, name := range commands {
		body, err := client.Schema(name)
		if err != nil {
			t.Fatalf("Schema(%q): %v", name, err)
		}
		var s struct {
			Ref string `json:"$ref"`
		}
		if err := json.Unmarshal(body, &s); err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimPrefix(s.Ref, "#/$defs/"); got != commandTypes[name] {
			t.Errorf("Schema(%q) is a %q, want %q", name, got, commandTypes[name])
		}
	}
}

func TestSchema(t *testing.T) {
	seen := map[string]bool{}
	for _, command := range client.Commands() {
		name := commandTypes[command]
		if seen[name] {
			continue
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			body, err := client.Schema(command)
			if err != nil {
				t.Fatalf("Schema(%q): %v", command, err)
			}
			var got bytes.Buffer
			if err := json.Indent(&got, body, "", "  "); err != nil {
				t.Fatalf("indent schema: %v", err)
			}
			got.WriteByte('\n')
			path := filepath.Join("testdata", "schema", name+".json")
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("Schema(%q) differs from %s; rerun with -update and review the diff", name, path)
			}
		})
	}
}

type nullableProp struct {
	OneOf []struct {
		Type string `json:"type"`
	} `json:"oneOf"`
}

func (p nullableProp) allowsNull() bool {
	for _, o := range p.OneOf {
		if o.Type == "null" {
			return true
		}
	}
	return false
}

func TestSchema_nullFieldsAreNullable(t *testing.T) {
	tests := []struct {
		command string
		def     string
		value   any
	}{
		{"transcript", "Transcript", view.Transcript{Runs: []view.TranscriptRun{}}},
		{"inbox", "InboxRow", view.InboxRow{Verbs: []view.InboxVerb{}}},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			body, err := client.Schema(tt.command)
			if err != nil {
				t.Fatal(err)
			}
			var schema struct {
				Defs map[string]struct {
					Properties map[string]nullableProp `json:"properties"`
				} `json:"$defs"`
			}
			if err := json.Unmarshal(body, &schema); err != nil {
				t.Fatal(err)
			}
			live, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err := json.Unmarshal(live, &fields); err != nil {
				t.Fatal(err)
			}
			for name, v := range fields {
				if v == nil && !schema.Defs[tt.def].Properties[name].allowsNull() {
					t.Errorf("%s.%s is null in live output but its schema forbids null", tt.def, name)
				}
			}
		})
	}
}

func TestSchema_unknown(t *testing.T) {
	_, err := client.Schema("nope")
	var cerr *client.Error
	if !errors.As(err, &cerr) || cerr.Code != client.ExitUsage {
		t.Errorf("Schema(nope) error = %v, want usage *client.Error", err)
	}
}
