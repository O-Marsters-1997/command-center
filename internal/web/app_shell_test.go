package web_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAppShell(t *testing.T) {
	t.Parallel()
	srv := newServer(openStore(t), testNow)
	paths := []string{
		"/", "/tickets", "/factory", "/f/auth", "/f/auth/graph", "/f/auth/launch", "/launch", "/build",
		"/s/o/r/7", "/s/o/r/7/changes", "/activity", "/insights", "/ticket/abc/log", "/repos", "/repos/o/r",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, `<div id="app">`) || !strings.Contains(body, "/assets/dist/app.js") {
				t.Errorf("GET %s did not return the app shell", path)
			}
		})
	}
}
