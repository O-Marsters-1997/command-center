package client_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

var update = flag.Bool("update", false, "rewrite the golden schemas")

func TestSchema(t *testing.T) {
	for _, name := range client.Commands() {
		t.Run(name, func(t *testing.T) {
			body, err := client.Schema(name)
			if err != nil {
				t.Fatalf("Schema(%q): %v", name, err)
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

func TestSchema_unknown(t *testing.T) {
	_, err := client.Schema("nope")
	var cerr *client.Error
	if !errors.As(err, &cerr) || cerr.Code != client.ExitUsage {
		t.Errorf("Schema(nope) error = %v, want usage *client.Error", err)
	}
}
