package web_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

func TestLaunchPreviewRoute(t *testing.T) {
	t.Parallel()

	got := do(t, newServer(seededStore(t, testNow), testNow), http.MethodPost, "/api/launch/preview", req{
		Form: url.Values{"picks": {"sandbox://CC-1", "sandbox://CC-404"}},
	})
	if got.Code != http.StatusOK {
		t.Fatalf("POST /api/launch/preview = %d, want 200", got.Code)
	}
	var preview struct {
		Summary string `json:"summary"`
		Picks   []struct {
			URL  string `json:"url"`
			Word string `json:"word"`
		} `json:"picks"`
	}
	if err := json.Unmarshal([]byte(got.Body), &preview); err != nil {
		t.Fatalf("decode POST /api/launch/preview: %v", err)
	}
	if len(preview.Picks) != 2 || preview.Picks[1].Word != "Refused" {
		t.Errorf("POST /api/launch/preview picks = %+v, want the unknown pick refused", preview.Picks)
	}
	if preview.Summary == "" {
		t.Error("POST /api/launch/preview summary is empty")
	}
}
