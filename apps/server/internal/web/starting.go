package web

import (
	"io/fs"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web/view"
)

func NewStarting(build string, assets fs.FS, state func() view.DaemonState) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, _ *http.Request) {
		if err := writeJSON(w, view.Status{State: state(), Build: build}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	if assets != nil {
		mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(assets)))
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || isAPI(r) || r.URL.Path == "/stream" {
			unavailable(w, r)
			return
		}
		serveShell(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("CC-Build", build)
		mux.ServeHTTP(w, r)
	})
}

func unavailable(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, view.ErrStarting.Error(), http.StatusServiceUnavailable)
}
