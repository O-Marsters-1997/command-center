package web

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/internal/plan/option"
)

func TestEncodeJSON(t *testing.T) {
	t.Parallel()

	type inner struct {
		Tags []string `json:"tags"`
	}
	type page struct {
		Rows   []inner            `json:"rows"`
		ByName map[string]inner   `json:"by_name"`
		Ptr    *inner             `json:"ptr"`
		Raw    []byte             `json:"raw"`
		Maybe  option.Option[int] `json:"maybe"`
		Kept   []string           `json:"kept"`
	}

	got, err := encodeJSON(page{
		Rows:   []inner{{}},
		ByName: map[string]inner{"a": {}},
		Ptr:    &inner{},
		Kept:   []string{"x"},
	})
	if err != nil {
		t.Fatalf("encodeJSON() error = %v", err)
	}
	want := `{"rows":[{"tags":[]}],"by_name":{"a":{"tags":[]}},"ptr":{"tags":[]},` +
		`"raw":null,"maybe":null,"kept":["x"]}` + "\n"
	if string(got) != want {
		t.Errorf("encodeJSON() = %s, want %s", got, want)
	}
}
