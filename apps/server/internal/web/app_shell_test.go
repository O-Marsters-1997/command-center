package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/htmltest"
)

func TestAppShell(t *testing.T) {
	t.Parallel()
	srv := newServer(openStore(t), testNow)
	paths := []string{
		"/", "/tickets", "/factory", "/f/auth", "/f/auth/graph", "/f/auth/launch", "/launch", "/build",
		"/s/o/r/7", "/s/o/r/7/changes", "/activity", "/insights", "/ticket/abc/log", "/anything/else", "/repos", "/repos/o/r",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
			}
			page := htmltest.Parse(t, rec.Body.String())
			page.One(t, `div#app`)
			page.One(t, `script[type="module"][src="/assets/app.js"]`)
		})
	}
}
