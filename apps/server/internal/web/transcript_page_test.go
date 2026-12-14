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

	t.Run("a url and its handle give the same transcript, carrying seq", func(t *testing.T) {
		t.Parallel()
		srv := newServer(detailStore(t, writeRunLog(t, ""), testNow, testNow), testNow)
		var got, other view.Transcript
		for ref, into := range map[string]*view.Transcript{
			"repo%2376": &got, "https://github.com/o/r/issues/76": &other,
		} {
			rec := do(t, srv, http.MethodGet, "/api/transcript?ref="+ref, req{})
			if rec.Code != http.StatusOK {
				t.Fatalf("GET transcript ref %s = %d, want 200: %s", ref, rec.Code, rec.Body)
			}
			if err := json.Unmarshal([]byte(rec.Body), into); err != nil {
				t.Fatalf("decode transcript: %v", err)
			}
		}
		if got.Seq == 0 {
			t.Error("transcript seq = 0, want a frame seq")
		}
		other.Seq = got.Seq
		if diff := cmp.Diff(got, other); diff != "" {
			t.Errorf("handle and url transcripts differ (-handle +url):\n%s", diff)
		}
	})

	t.Run("an unknown ref is 404", func(t *testing.T) {
		t.Parallel()
		rec := do(t, newServer(openStore(t), testNow), http.MethodGet, "/api/transcript?ref=repo%239", req{})
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET transcript of unknown ref = %d, want 404", rec.Code)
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
