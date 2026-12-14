package client_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/client"
)

func TestClient_RecordUsage(t *testing.T) {
	t.Parallel()

	t.Run("posts the payload to the Daemon", func(t *testing.T) {
		t.Parallel()
		var gotRoute, gotBody string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			gotRoute, gotBody = r.Method+" "+r.URL.Path, string(body)
			w.WriteHeader(http.StatusNoContent)
		}))
		defer srv.Close()

		var warn bytes.Buffer
		(&client.Client{Base: srv.URL, Warn: &warn}).RecordUsage(t.Context(), strings.NewReader(`{"a":1}`))
		if gotRoute != "POST /api/usage" || gotBody != `{"a":1}` || warn.Len() != 0 {
			t.Errorf("sent %q with %q and warned %q, want POST /api/usage with the payload and no warning", gotRoute, gotBody, warn.String())
		}
	})

	t.Run("drops the payload with one warning line when the Daemon is down", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.NotFoundHandler())
		base := srv.URL
		srv.Close()

		var warn bytes.Buffer
		(&client.Client{Base: base, Warn: &warn}).RecordUsage(t.Context(), strings.NewReader(`{}`))
		if got := warn.String(); !strings.HasPrefix(got, "record usage: ") || strings.Count(got, "\n") != 1 {
			t.Errorf("warned %q, want one line starting record usage:", got)
		}
	})
}
