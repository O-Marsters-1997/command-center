package main

import (
	"io"
	"log/slog"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

const markVisitRoute = "POST /api/visit"

var postRoute = regexp.MustCompile(`"(POST /[^"]+)"`)

var routeCommands = map[string]string{
	"POST /api/s/{owner}/{name}/{n}/changes/comments":             "comments add",
	"POST /api/s/{owner}/{name}/{n}/changes/comments/restore":     "comments restore",
	"POST /api/s/{owner}/{name}/{n}/changes/comments/{id}":        "comments edit",
	"POST /api/s/{owner}/{name}/{n}/changes/comments/{id}/delete": "comments delete",
	"POST /api/s/{owner}/{name}/{n}/changes/request":              "request-changes",
	"POST /api/s/{owner}/{name}/{n}/changes/raise":                "verb",
	"POST /api/comments/{id}":                                     "comments edit",
	"POST /api/comments/{id}/delete":                              "comments delete",
	"POST /api/comments/{id}/restore":                             "comments restore",
	"POST /api/repos/track":                                       "repo track",
	"POST /api/features/{feature}/import":                         "feature import",
	"POST /api/launch":                                            "launch",
	"POST /api/launch/preview":                                    "launch preview",
	"POST /api/verb":                                              "verb",
	"POST /api/verb/undo":                                         "undo",
	"POST /api/intents/{id}/undo":                                 "undo",
	"POST /api/usage":                                             "record-usage",
}

var routesWithoutCommand = []string{
	"POST /api/repos/{owner}/{name}/refresh",
	"POST /api/launch/open",
	"POST /api/launch/pause",
	"POST /api/launch/resume",
	"POST /api/ticket",
	"POST /api/projects",
	"POST /api/projects/{name}",
	"POST /api/projects/{name}/delete",
	"POST /api/repos/{owner}/{name}/project",
}

func registeredPosts(t *testing.T) []string {
	t.Helper()
	var routes []string
	for _, path := range []string{
		"../../apps/server/internal/web/server.go",
		"../../apps/server/internal/services/repos/module.go",
	} {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range postRoute.FindAllStringSubmatch(string(src), -1) {
			routes = append(routes, m[1])
		}
	}
	slices.Sort(routes)
	return slices.Compact(routes)
}

func hasCommand(root *cli.Command, path string) bool {
	cmd := root
	for name := range strings.FieldsSeq(path) {
		cmd = cmd.Command(name)
		if cmd == nil {
			return false
		}
	}
	return true
}

func TestUIPostsHaveCommands(t *testing.T) {
	t.Parallel()
	root := newApp(slog.New(slog.DiscardHandler), io.Discard, io.Discard)

	for _, route := range registeredPosts(t) {
		command, mapped := routeCommands[route]
		switch {
		case route == markVisitRoute:
		case mapped:
			if !hasCommand(root, command) {
				t.Errorf("%s maps to %q, which ccx does not have", route, command)
			}
		case !slices.Contains(routesWithoutCommand, route):
			t.Errorf("%s has no ccx command: map it in routeCommands (ADR 20)", route)
		}
	}

	registered := registeredPosts(t)
	for _, route := range append(slices.Collect(maps.Keys(routeCommands)), routesWithoutCommand...) {
		if !slices.Contains(registered, route) {
			t.Errorf("%s is listed here but no longer registered", route)
		}
	}
	for _, route := range routesWithoutCommand {
		if _, mapped := routeCommands[route]; mapped {
			t.Errorf("%s is mapped and still listed as without a command", route)
		}
	}
}
