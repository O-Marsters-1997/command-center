package web_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestTranscriptPage(t *testing.T) {
	t.Parallel()

	t.Run("lists the ticket's runs with their turns", func(t *testing.T) {
		t.Parallel()
		logPath := writeRunLog(t, `{"type":"assistant","timestamp":"2026-08-20T12:00:00Z",`+
			`"message":{"content":[{"type":"text","text":"Shipped the rail."}]}}`+"\n")
		rec := do(t, newServer(detailStore(t, logPath, testNow, testNow), testNow),
			http.MethodGet, "/api/s/o/r/76/transcript", req{})
		if rec.Code != http.StatusOK {
			t.Fatalf("GET transcript = %d, want 200: %s", rec.Code, rec.Body)
		}
		var got view.Transcript
		if err := json.Unmarshal([]byte(rec.Body), &got); err != nil {
			t.Fatalf("decode transcript: %v", err)
		}

		want := []view.TranscriptRun{{
			Index: 1, Kind: "agent", End: view.RunEndRunning,
			Turns: []view.Turn{{Who: view.TurnAgent, Body: "Shipped the rail."}},
		}}
		if diff := cmp.Diff(want, got.Runs); diff != "" {
			t.Errorf("transcript runs mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("an unknown ticket is 404", func(t *testing.T) {
		t.Parallel()
		rec := do(t, newServer(openStore(t), testNow), http.MethodGet, "/api/s/o/r/9/transcript", req{})
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET transcript of unknown ticket = %d, want 404", rec.Code)
		}
	})
}
