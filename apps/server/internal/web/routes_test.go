package web_test

import (
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers/handlerstest"
)

func TestRoutes(t *testing.T) {
	t.Parallel()
	server := newServer(openStore(t), testNow)

	t.Run("malformed form", func(t *testing.T) {
		t.Parallel()
		handlerstest.RejectsMalformedForm(t, server,
			"POST /api/verb", "POST /api/verb/undo", "POST /api/launch", "POST /api/projects")
	})
	t.Run("unknown ticket", func(t *testing.T) {
		t.Parallel()
		handlerstest.RejectsUnknownTicket(t, server,
			"GET /api/s/{owner}/{name}/{n}", "GET /api/s/{owner}/{name}/{n}/changes")
	})
	t.Run("etag", func(t *testing.T) {
		t.Parallel()
		handlerstest.ServesETag(t, server,
			"GET /api/home", "GET /api/tickets", "GET /api/launch", "GET /api/activity", "GET /api/activity/tray",
			"GET /api/memory", "GET /api/keymap", "GET /api/rail", "GET /api/repos", "GET /api/factory", "GET /api/insights")
	})
}
