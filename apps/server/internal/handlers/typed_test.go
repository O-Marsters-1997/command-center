package handlers_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
)

type echoQuery struct {
	Owner string   `path:"owner"`
	Q     string   `query:"q"`
	N     int      `query:"n,required"`
	Tags  []string `query:"tag"`
}

func echo(_ context.Context, q echoQuery) (echoQuery, error) { return q, nil }

func TestView(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.Handle("GET /{owner}", handlers.View(slog.New(slog.DiscardHandler), echo))

	t.Run("decodes path, query, int and repeated values", func(t *testing.T) {
		t.Parallel()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/acme?q=hi&n=5&tag=a&tag=b", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", w.Code, w.Body)
		}
		var got echoQuery
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		want := echoQuery{Owner: "acme", Q: "hi", N: 5, Tags: []string{"a", "b"}}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("view model mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("a non-numeric or missing required int is a 400", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{"/acme?n=five", "/acme"} {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
			if w.Code != http.StatusBadRequest {
				t.Errorf("GET %s status = %d, want 400", target, w.Code)
			}
		}
	})

	t.Run("answers a matching If-None-Match with 304", func(t *testing.T) {
		t.Parallel()
		first := httptest.NewRecorder()
		mux.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/acme?n=1", nil))
		r := httptest.NewRequest(http.MethodGet, "/acme?n=1", nil)
		r.Header.Set("If-None-Match", first.Header().Get("ETag"))
		second := httptest.NewRecorder()
		mux.ServeHTTP(second, r)
		if second.Code != http.StatusNotModified {
			t.Errorf("status = %d, want 304", second.Code)
		}
	})
}

type verbIn struct {
	Ticket string `form:"ticket"`
}

func TestForm(t *testing.T) {
	t.Parallel()

	fn := func(_ context.Context, in verbIn) (verbIn, error) { return in, nil }
	h := handlers.Form(slog.New(slog.DiscardHandler), fn)
	r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(url.Values{"ticket": {"t1"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var got verbIn
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Ticket != "t1" {
		t.Errorf("Form response = %q (%v), want ticket t1", w.Body, err)
	}
}

func TestEncodeJSON(t *testing.T) {
	t.Parallel()

	type inner struct {
		Tags []string `json:"tags"`
	}
	type page struct {
		Rows   []inner          `json:"rows"`
		ByName map[string]inner `json:"by_name"`
		Ptr    *inner           `json:"ptr"`
		Raw    []byte           `json:"raw"`
		Kept   []string         `json:"kept"`
	}

	got, err := handlers.EncodeJSON(page{
		Rows:   []inner{{}},
		ByName: map[string]inner{"a": {}},
		Ptr:    &inner{},
		Kept:   []string{"x"},
	})
	if err != nil {
		t.Fatalf("EncodeJSON() error = %v", err)
	}
	want := `{"rows":[{"tags":[]}],"by_name":{"a":{"tags":[]}},"ptr":{"tags":[]},` +
		`"raw":null,"kept":["x"]}` + "\n"
	if string(got) != want {
		t.Errorf("EncodeJSON() = %s, want %s", got, want)
	}
}
