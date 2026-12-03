package view_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func TestShortAge(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../../../../testdata/ages.json")
	if err != nil {
		t.Fatalf("ReadFile(ages.json): %v", err)
	}
	var cases []struct {
		Seconds int64  `json:"seconds"`
		Want    string `json:"want"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("Unmarshal(ages.json): %v", err)
	}
	for _, tc := range cases {
		if got := view.ShortAge(time.Duration(tc.Seconds) * time.Second); got != tc.Want {
			t.Errorf("shortAge(%ds) = %q, want %q", tc.Seconds, got, tc.Want)
		}
	}
}

func TestAge_wire(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(view.Age{Age: "3m", Stamp: "2026-08-20T12:00:00Z"})
	if err != nil {
		t.Fatalf("Marshal(Age): %v", err)
	}
	if got, want := string(data), `{"stamp":"2026-08-20T12:00:00Z"}`; got != want {
		t.Errorf("Marshal(Age) = %s, want %s", got, want)
	}
}
