package web_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/repos"
)

func TestTrack(t *testing.T) {
	t.Parallel()

	for name, run := range map[string]func(*testing.T){
		"queues one intent without consulting the tracker":      testTrackQueuesOneIntent,
		"queues the trimmed seed path, refusing a relative one": testTrackSeedPath,
		"redirects to the repo page":                            testTrackRedirects,
		"rejects a name that is not owner/name":                 testTrackRejectsBadName,
	} {
		t.Run(name, run)
	}
}

func testTrackQueuesOneIntent(t *testing.T) {
	t.Helper()
	t.Parallel()
	st := openStore(t)
	source := func(tracker.Kind, string) (tracker.Source, error) {
		t.Error("track handler consulted tracker source")
		return nil, nil
	}
	server := openTrackedServer(st, fixedClock(testNow), "", source)

	request := req{Form: url.Values{"repo": {"acme/new"}}}
	first := do(t, server, http.MethodPost, "/api/repos/track", request)
	second := do(t, server, http.MethodPost, "/api/repos/track", request)

	for _, rec := range []resp{first, second} {
		if rec.Code != http.StatusSeeOther {
			t.Errorf("POST /api/repos/track = %d, want 303", rec.Code)
		}
	}
	intents, err := st.PendingVerbIntents(t.Context(), derive.VerbTrack)
	if err != nil || len(intents) != 1 || intents[0].TicketID != "acme/new" {
		t.Errorf("pending track intents = %+v (err %v), want exactly acme/new", intents, err)
	}
	tracked, err := repos.New(cctest.Pool(st), nil, nil, nil, nil).Repos(t.Context())
	if err != nil || len(tracked) != 0 {
		t.Errorf("repos = %+v (err %v), want the handler to write no row", tracked, err)
	}
}

func testTrackSeedPath(t *testing.T) {
	t.Helper()
	t.Parallel()
	st := openStore(t)
	server := openServer(st, fixedClock(testNow), "")

	relative := do(t, server, http.MethodPost, "/api/repos/track",
		req{Form: url.Values{"repo": {"acme/new"}, "seed_path": {"relative/clone"}}})
	if relative.Code != http.StatusBadRequest {
		t.Errorf("Track with a relative seed path = %d, want 400", relative.Code)
	}
	do(t, server, http.MethodPost, "/api/repos/track",
		req{Form: url.Values{"repo": {"acme/new"}, "seed_path": {" /home/me/new "}}})

	intents, err := st.PendingVerbIntents(t.Context(), derive.VerbTrack)
	if err != nil || len(intents) != 1 || intents[0].Payload != "/home/me/new" {
		t.Errorf("pending track intents = %+v (err %v), want one carrying /home/me/new", intents, err)
	}
}

func testTrackRedirects(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := openServer(openStore(t), fixedClock(testNow), "")

	rec := do(t, server, http.MethodPost, "/api/repos/track", req{Form: url.Values{"repo": {"acme/new"}}})

	if rec.Code != http.StatusSeeOther || rec.Location != "/repos/acme/new" {
		t.Errorf("status = %d, Location = %q", rec.Code, rec.Location)
	}
}

func testTrackRejectsBadName(t *testing.T) {
	t.Helper()
	st := openStore(t)
	server := openServer(st, fixedClock(testNow), "")

	for _, tt := range []struct{ name, repo string }{
		{name: "empty"},
		{name: "missing repo", repo: "acme"},
		{name: "extra segment", repo: "acme/a/b"},
		{name: "space", repo: "acme/ x"},
		{name: "parent segments", repo: "../.."},
		{name: "dot segments", repo: "./."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, server, http.MethodPost, "/api/repos/track", req{Form: url.Values{"repo": {tt.repo}}})
			if rec.Code != http.StatusBadRequest {
				t.Errorf("Track %q = %d, want 400", tt.repo, rec.Code)
			}
		})
	}
	intents, err := st.PendingVerbIntents(t.Context(), derive.VerbTrack)
	if err != nil {
		t.Fatalf("PendingVerbIntents(track): %v", err)
	}
	if len(intents) != 0 {
		t.Errorf("pending track intents = %+v, want none", intents)
	}
}
