package web_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

type statuslineRecorder struct{ got []agentlog.Reading }

func (r *statuslineRecorder) RecordStatusline(_ context.Context, readings []agentlog.Reading) error {
	r.got = append(r.got, readings...)
	return nil
}

func TestHandleUsage(t *testing.T) {
	t.Parallel()

	post := func(t *testing.T, body string) (*httptest.ResponseRecorder, *statuslineRecorder) {
		t.Helper()
		recorder := &statuslineRecorder{}
		server := web.NewServer(web.Deps{
			Logger: slog.New(slog.DiscardHandler), Clock: fixedClock(testNow), Statusline: recorder,
		})
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/usage", strings.NewReader(body)))
		return rec, recorder
	}

	t.Run("records the statusline's rate limits", func(t *testing.T) {
		t.Parallel()
		rec, recorder := post(t, `{"rate_limits":{"five_hour":{"used_percentage":42,"resets_at":4102444800}}}`)
		if rec.Code != http.StatusNoContent || len(recorder.got) != 1 || recorder.got[0].Utilization != 0.42 {
			t.Errorf("POST /api/usage = %d with readings %+v, want 204 and one 0.42 reading", rec.Code, recorder.got)
		}
		if want := time.Unix(4102444800, 0).UTC(); !recorder.got[0].ResetsAt.Equal(want) {
			t.Errorf("reading resets at %v, want %v", recorder.got[0].ResetsAt, want)
		}
	})

	t.Run("refuses a payload that is not JSON", func(t *testing.T) {
		t.Parallel()
		rec, recorder := post(t, "not json")
		if rec.Code != http.StatusBadRequest || len(recorder.got) != 0 {
			t.Errorf("POST /api/usage = %d with readings %+v, want 400 and none", rec.Code, recorder.got)
		}
	})
}
