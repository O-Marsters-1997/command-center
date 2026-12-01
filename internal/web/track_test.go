package web_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/O-Marsters-1997/command-center/internal/adapter/tracker"
	"github.com/O-Marsters-1997/command-center/internal/plan"
	storepkg "github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/web"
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
	source := web.WithTrackerSource(func(tracker.Kind, string) (tracker.Source, error) {
		t.Error("track handler consulted tracker source")
		return nil, nil
	})
	server := openServer(st, fixedClock(testNow), "", source)

	request := req{Form: url.Values{"repo": {"acme/new"}}}
	first := do(t, server, http.MethodPost, "/repos/track", request)
	second := do(t, server, http.MethodPost, "/repos/track", request)

	for _, rec := range []resp{first, second} {
		if rec.Code != http.StatusSeeOther {
			t.Errorf("POST /repos/track = %d, want 303", rec.Code)
		}
	}
	intents, err := st.PendingVerbIntents(t.Context(), plan.VerbTrack)
	if err != nil || len(intents) != 1 || intents[0].TicketID != "acme/new" {
		t.Errorf("pending track intents = %+v (err %v), want exactly acme/new", intents, err)
	}
	repos, err := st.Repos(t.Context())
	if err != nil || len(repos) != 0 {
		t.Errorf("repos = %+v (err %v), want the handler to write no row", repos, err)
	}
}

func testTrackSeedPath(t *testing.T) {
	t.Helper()
	t.Parallel()
	st := openStore(t)
	server := openServer(st, fixedClock(testNow), "")

	relative := do(t, server, http.MethodPost, "/repos/track",
		req{Form: url.Values{"repo": {"acme/new"}, "seed_path": {"relative/clone"}}})
	if relative.Code != http.StatusBadRequest {
		t.Errorf("Track with a relative seed path = %d, want 400", relative.Code)
	}
	do(t, server, http.MethodPost, "/repos/track",
		req{Form: url.Values{"repo": {"acme/new"}, "seed_path": {" /home/me/new "}}})

	intents, err := st.PendingVerbIntents(t.Context(), plan.VerbTrack)
	if err != nil || len(intents) != 1 || intents[0].Payload != "/home/me/new" {
		t.Errorf("pending track intents = %+v (err %v), want one carrying /home/me/new", intents, err)
	}
}

func testTrackRedirects(t *testing.T) {
	t.Helper()
	t.Parallel()
	server := openServer(openStore(t), fixedClock(testNow), "")

	rec := do(t, server, http.MethodPost, "/repos/track", req{Form: url.Values{"repo": {"acme/new"}}})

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
			rec := do(t, server, http.MethodPost, "/repos/track", req{Form: url.Values{"repo": {tt.repo}}})
			if rec.Code != http.StatusBadRequest {
				t.Errorf("Track %q = %d, want 400", tt.repo, rec.Code)
			}
		})
	}
	intents, err := st.PendingVerbIntents(t.Context(), plan.VerbTrack)
	if err != nil {
		t.Fatalf("PendingVerbIntents(track): %v", err)
	}
	if len(intents) != 0 {
		t.Errorf("pending track intents = %+v, want none", intents)
	}
}

func consumeTrack(t *testing.T, st *storepkg.Store) {
	t.Helper()
	intents, err := st.PendingVerbIntents(t.Context(), plan.VerbTrack)
	if err != nil {
		t.Fatalf("PendingVerbIntents(track): %v", err)
	}
	for _, intent := range intents {
		if err := st.ConsumeVerbIntent(t.Context(), intent.ID, storepkg.Consumption{At: testNow}); err != nil {
			t.Fatalf("ConsumeVerbIntent(%d): %v", intent.ID, err)
		}
	}
}
