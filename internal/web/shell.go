package web

import "net/http"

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
