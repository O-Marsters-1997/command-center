package web

import (
	"net/http"
	"strings"
)

const shellHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>command-center</title>
<link rel="stylesheet" href="/assets/app.css">
<script type="module" src="/assets/dist/app.js"></script>
</head>
<body>
<div id="app"></div>
</body>
</html>
`

func serveShell(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(shellHTML))
}

func (s *Server) logOrShell(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		s.handle(s.handleLog).ServeHTTP(w, r)
		return
	}
	serveShell(w, r)
}

type pageHandler func(http.ResponseWriter, *http.Request) error

func (s *Server) legacyPages() map[string]pageHandler {
	return map[string]pageHandler{
		"/{$}":                          s.handleIndex,
		"/tickets":                      s.handleTickets,
		"/factory":                      s.handleFactory,
		"/f/{feature}":                  s.handleFeature,
		"/f/{feature}/graph":            s.handleFeatureGraph,
		"/f/{feature}/launch":           s.handleFeatureLaunch,
		"/launch":                       s.handleLaunchPicker,
		"/build":                        s.handleBuild,
		"/s/{owner}/{name}/{n}/changes": s.handleChanges,
		"/activity":                     s.handleActivity,
		"/insights":                     s.handleInsightsPage,
		"/repos":                        s.handleRepos,
		"/repos/{owner}/{name}":         s.handleRepo,
	}
}
