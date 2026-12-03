package handlerstest

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var placeholder = regexp.MustCompile(`\{[^}]+\}`)

func split(t *testing.T, route string) (method, path string) {
	t.Helper()
	method, path, ok := strings.Cut(route, " ")
	if !ok {
		t.Fatalf("route %q must be \"METHOD /path\"", route)
	}
	return method, path
}

func fill(path string, values map[string]string) string {
	return placeholder.ReplaceAllStringFunc(path, func(p string) string {
		if v, ok := values[p]; ok {
			return v
		}
		return "x"
	})
}

func RejectsMalformedForm(t *testing.T, h http.Handler, routes ...string) {
	t.Helper()
	for _, route := range routes {
		method, path := split(t, route)
		req := httptest.NewRequest(method, fill(path, nil), strings.NewReader("a=%zz"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s with a malformed form: status = %d, want %d", route, w.Code, http.StatusBadRequest)
		}
	}
}

func RejectsUnknownTicket(t *testing.T, h http.Handler, routes ...string) {
	t.Helper()
	unknown := map[string]string{"{owner}": "owner", "{name}": "repo", "{n}": "999999"}
	for _, route := range routes {
		method, path := split(t, route)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, fill(path, unknown), http.NoBody))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s for an unknown ticket: status = %d, want %d", route, w.Code, http.StatusNotFound)
		}
	}
}

func ServesETag(t *testing.T, h http.Handler, routes ...string) {
	t.Helper()
	for _, route := range routes {
		method, path := split(t, route)
		target := fill(path, nil)
		first := httptest.NewRecorder()
		h.ServeHTTP(first, httptest.NewRequest(method, target, http.NoBody))
		etag := first.Header().Get("ETag")
		if first.Code != http.StatusOK || etag == "" {
			t.Errorf("%s: status = %d, ETag = %q, want 200 and an ETag", route, first.Code, etag)
			continue
		}
		again := httptest.NewRequest(method, target, http.NoBody)
		again.Header.Set("If-None-Match", etag)
		second := httptest.NewRecorder()
		h.ServeHTTP(second, again)
		if second.Code != http.StatusNotModified {
			t.Errorf("%s with a matching If-None-Match: status = %d, want %d", route, second.Code, http.StatusNotModified)
		}
	}
}
