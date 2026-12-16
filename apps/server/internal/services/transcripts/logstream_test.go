package transcripts_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/reconciletest"
	storepkg "github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/store"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/transcripts"
)

const logTicket = "https://github.com/o/r/issues/77"

var (
	testNow     = time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	eventStream = http.Header{"Accept": {"text/event-stream"}}
)

func logStreamPath(from int64) string {
	return fmt.Sprintf("/api/ticket/%s/log?from=%d", url.PathEscape(logTicket), from)
}

func newHandler(st *storepkg.Store) http.Handler {
	logger := slog.New(slog.DiscardHandler)
	rec := reconcile.New(st, nil, config.Config{}, reconciletest.BuiltinSource())
	module := transcripts.New(rec, claude.Logs{}, logger)
	mux := http.NewServeMux()
	module.Routes(mux)
	return mux
}

func openTicketStore(t *testing.T) *storepkg.Store {
	t.Helper()

	store := cctest.Store(t)
	reconciletest.Tickets(t, store, storepkg.Ticket{URL: logTicket, Repo: "repo", Branch: "cc-77"})
	return store
}

func runStore(t *testing.T, logPath string, now time.Time) (*storepkg.Store, int64) {
	t.Helper()

	store := openTicketStore(t)
	runID := reconciletest.Run(t, store, reconciletest.RunOpts{
		TicketURL: logTicket, Kind: "agent", PromptHash: "hash-1",
		Pgid: 4242, StartedAt: now, LogPath: logPath,
	})
	return store, runID
}

func appendLines(t *testing.T, path string, lines ...string) {
	t.Helper()

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("OpenFile(%s): %v", path, err)
	}
	defer func() { _ = f.Close() }()
	for _, line := range lines {
		if _, err := f.WriteString(line + "\n"); err != nil {
			t.Fatalf("WriteString(%s): %v", path, err)
		}
	}
}

func jsonToolLine(text string) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":"2026-08-20T12:00:00Z",`+
		`"message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":%q}}]}}`, text)
}

func writeRunLog(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "run.jsonl")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
	return path
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()

	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", name, err)
	}
	return string(body)
}

type sseEvent struct {
	Name string
	ID   string
	Data string
}

func parseSSE(body string) []sseEvent {
	var events []sseEvent
	for _, frame := range strings.Split(body, "\n\n") {
		if frame == "" {
			continue
		}
		var e sseEvent
		for _, line := range strings.Split(frame, "\n") {
			field, value, _ := strings.Cut(line, ":")
			value = strings.TrimPrefix(value, " ")
			switch field {
			case "event":
				e.Name = value
			case "id":
				e.ID = value
			case "data":
				e.Data = value
			}
		}
		events = append(events, e)
	}
	return events
}

func messageEvents(events []sseEvent) []sseEvent {
	var out []sseEvent
	for _, e := range events {
		if e.Name == "" {
			out = append(out, e)
		}
	}
	return out
}

func decodeLine(t *testing.T, e sseEvent) transcripts.LogLine {
	t.Helper()

	var line transcripts.LogLine
	if err := json.Unmarshal([]byte(e.Data), &line); err != nil {
		t.Fatalf("stream data %q is not a JSON log line: %v", e.Data, err)
	}
	return line
}

func decodeLines(t *testing.T, events []sseEvent) []transcripts.LogLine {
	t.Helper()

	var lines []transcripts.LogLine
	for _, e := range messageEvents(events) {
		lines = append(lines, decodeLine(t, e))
	}
	return lines
}

func callArgs(t *testing.T, events []sseEvent) []string {
	t.Helper()

	var args []string
	for _, line := range decodeLines(t, events) {
		args = append(args, line.Arg)
	}
	return args
}

type flushObserver struct {
	http.ResponseWriter
	onFlush func()
}

func (w flushObserver) Flush() {
	w.ResponseWriter.(http.Flusher).Flush()
	w.onFlush()
}

func get(h http.Handler, target string, header http.Header) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	for key, values := range header {
		request.Header[key] = values
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request)
	return rec
}

func streamBatches(
	t *testing.T, store *storepkg.Store, path string, header http.Header, batches int,
	afterFlush func(flush int, body string),
) string {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	server := newHandler(store)
	flushed := 0
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := w.(*httptest.ResponseRecorder)
		server.ServeHTTP(flushObserver{ResponseWriter: w, onFlush: func() {
			flushed++
			if afterFlush != nil {
				afterFlush(flushed, rec.Body.String())
			}
			if flushed == batches {
				cancel()
			}
		}}, r.WithContext(ctx))
	})
	rec := get(h, path, header)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200: %s", path, rec.Code, rec.Body)
	}
	if flushed < batches {
		t.Fatalf("GET %s returned after %d flushes, want %d", path, flushed, batches)
	}
	return rec.Body.String()
}

func streamedFrom(t *testing.T, logPath string, query string) []sseEvent {
	t.Helper()

	store, _ := runStore(t, logPath, testNow)
	return parseSSE(streamBatches(t, store, logStreamPath(0)+query, eventStream, 1, nil))
}

func endRun(t *testing.T, store *storepkg.Store, runID int64, at time.Time) {
	t.Helper()

	if err := store.RecordDisposition(t.Context(), storepkg.Disposition{
		RunID: derive.RunID(runID), Outcome: derive.OutcomePush, ExitCode: option.None[int](),
		Cost: option.None[float64](), EndedAt: at,
	}); err != nil {
		t.Fatalf("RecordDisposition(%d): %v", runID, err)
	}
}

func unreachableStore(t *testing.T) *storepkg.Store {
	t.Helper()
	dsn := cctest.DSN(t)
	cfg, err := pgconn.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	upstream := net.JoinHostPort(cfg.Host, strconv.Itoa(int(cfg.Port)))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	var (
		mu    sync.Mutex
		conns []net.Conn
	)
	go func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			server, err := net.Dial("tcp", upstream)
			if err != nil {
				_ = client.Close()
				return
			}
			mu.Lock()
			conns = append(conns, client, server)
			mu.Unlock()
			go func() { _, _ = io.Copy(server, client) }()
			go func() { _, _ = io.Copy(client, server) }()
		}
	}()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("Parse DSN: %v", err)
	}
	u.Host = ln.Addr().String()
	st, err := storepkg.OpenStore(u.String(), storepkg.SkipMigrate(), storepkg.MaxOpenConns(1))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	_ = ln.Close()
	mu.Lock()
	defer mu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
	return st
}

func TestModule_Routes_unreachableDatabase(t *testing.T) {
	t.Parallel()
	reconciler := reconcile.New(unreachableStore(t), nil, config.Config{}, reconciletest.BuiltinSource())
	module := transcripts.New(reconciler, claude.Logs{}, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	module.Routes(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, logStreamPath(0), nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("GET %s = %d, want %d", logStreamPath(0), rec.Code, http.StatusServiceUnavailable)
	}
}

func TestModule_ServeLog(t *testing.T) {
	t.Parallel()

	t.Run("streams one JSON log line per event", func(t *testing.T) {
		t.Parallel()
		logPath := filepath.Join(t.TempDir(), "run.jsonl")
		first, xss, third := jsonToolLine("first"), jsonToolLine(`<script>alert(1)</script>`), jsonToolLine("third")
		appendLines(t, logPath, first, xss, third)
		store, _ := runStore(t, logPath, testNow)

		body := streamBatches(t, store, logStreamPath(0), eventStream, 1, nil)

		events := parseSSE(body)
		messages := messageEvents(events)
		if len(messages) != 3 {
			t.Fatalf("stream carried %d events, want 3: %q", len(messages), body)
		}
		if want := strconv.Itoa(len(first) + 1); messages[0].ID != want {
			t.Errorf("first event id = %q, want %q", messages[0].ID, want)
		}
		wantArgs := []string{"first", `<script>alert(1)</script>`, "third"}
		if diff := cmp.Diff(wantArgs, callArgs(t, events)); diff != "" {
			t.Errorf("streamed call args mismatch (-want +got):\n%s", diff)
		}
		if lines := decodeLines(t, events); lines[0].Shape != transcripts.LineCall || lines[0].Verb != "Ran" {
			t.Errorf("first line = %+v, want a Ran call", lines[0])
		}
	})

	t.Run("applies the log filter", func(t *testing.T) {
		t.Parallel()
		logPath := writeRunLog(t, readTestdata(t, "run.jsonl"))
		lines := decodeLines(t, streamedFrom(t, logPath, "&log=fails"))

		if len(lines) != 1 || !strings.Contains(lines[0].Output, "FAIL") || !lines[0].Failed {
			t.Fatalf("log=fails streamed %+v, want the run's one failure", lines)
		}
	})

	t.Run("carries multi-line output as one event", func(t *testing.T) {
		t.Parallel()
		logPath := writeRunLog(t, `{"type":"user","message":{"content":[{"type":"tool_result","is_error":true,`+
			`"content":"--- FAIL: TestX\nwant y"}]}}`+"\n")
		events := streamedFrom(t, logPath, "")

		lines := decodeLines(t, events)
		if len(events) != 1 || len(lines) != 1 || !strings.Contains(lines[0].Output, "--- FAIL: TestX\nwant y") {
			t.Errorf("stream = %+v, want one event holding both output lines", events)
		}
	})

	t.Run("resumes from the offset the page drew", func(t *testing.T) {
		t.Parallel()
		logPath := filepath.Join(t.TempDir(), "run.jsonl")
		alreadyRead, newOne := jsonToolLine("already read"), jsonToolLine("new one")
		appendLines(t, logPath, alreadyRead, newOne)
		store, _ := runStore(t, logPath, testNow)

		body := streamBatches(t, store, logStreamPath(int64(len(alreadyRead)+1)), eventStream, 1, nil)

		if diff := cmp.Diff([]string{"new one"}, callArgs(t, parseSSE(body))); diff != "" {
			t.Errorf("streamed call args after the offset mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("resumes a reconnect from Last-Event-ID", func(t *testing.T) {
		t.Parallel()
		logPath := filepath.Join(t.TempDir(), "run.jsonl")
		seen, notYet := jsonToolLine("seen already"), jsonToolLine("not yet")
		appendLines(t, logPath, seen, notYet)
		store, _ := runStore(t, logPath, testNow)
		header := http.Header{"Accept": {"text/event-stream"}, "Last-Event-Id": {strconv.Itoa(len(seen) + 1)}}

		body := streamBatches(t, store, logStreamPath(0), header, 1, nil)

		if diff := cmp.Diff([]string{"not yet"}, callArgs(t, parseSSE(body))); diff != "" {
			t.Errorf("reconnect call args mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("stays open for a ticket with no run", func(t *testing.T) {
		t.Parallel()
		body := streamBatches(t, openTicketStore(t), logStreamPath(0), eventStream, 2, nil)

		if body != "" {
			t.Errorf("stream for a ticket with no run = %q, want nothing yet and still open", body)
		}
	})

	t.Run("sends an error frame when the log is unread", func(t *testing.T) {
		t.Parallel()
		store, runID := runStore(t, t.TempDir(), testNow)
		endRun(t, store, runID, testNow)

		rec := get(newHandler(store), logStreamPath(0), eventStream)

		if body := rec.Body.String(); !strings.Contains(body, "event: error\ndata: ") {
			t.Errorf("stream = %q, want an error frame", body)
		}
	})

	t.Run("refuses a malformed offset", func(t *testing.T) {
		t.Parallel()
		target := fmt.Sprintf("/api/ticket/%s/log?from=abc", url.PathEscape(logTicket))
		if rec := get(newHandler(openTicketStore(t)), target, eventStream); rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("follows appended lines after the run has ended", func(t *testing.T) {
		t.Parallel()
		logPath := filepath.Join(t.TempDir(), "run.jsonl")
		appendLines(t, logPath, jsonToolLine("before"))
		store, runID := runStore(t, logPath, testNow)
		endRun(t, store, runID, testNow)

		body := streamBatches(t, store, logStreamPath(0), eventStream, 2, func(flush int, body string) {
			if flush == 1 {
				if !strings.Contains(body, "before") || strings.Contains(body, "after") {
					t.Errorf("first flush = %q, want only the initial event", body)
				}
				appendLines(t, logPath, jsonToolLine("after"))
			}
		})

		if diff := cmp.Diff([]string{"before", "after"}, callArgs(t, parseSSE(body))); diff != "" {
			t.Errorf("streamed call args mismatch (-want +got):\n%s", diff)
		}
		if strings.Contains(body, "event: end") {
			t.Errorf("stream closed on a finished run: %q", body)
		}
	})

	t.Run("carries a resumed run into the same stream behind a run boundary", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		first, second := filepath.Join(dir, "1.jsonl"), filepath.Join(dir, "2.jsonl")
		appendLines(t, first, jsonToolLine("first run"))
		store, runID := runStore(t, first, testNow)
		endRun(t, store, runID, testNow)

		body := streamBatches(t, store, logStreamPath(0), eventStream, 3, func(flush int, _ string) {
			if flush != 1 {
				return
			}
			appendLines(t, first, jsonToolLine("late first run"))
			appendLines(t, second, jsonToolLine("reply"))
			reconciletest.Run(t, store, reconciletest.RunOpts{
				TicketURL: logTicket, Kind: derive.RunKindFollowUp, PromptHash: "hash-2",
				Pgid: 4243, StartedAt: testNow.Add(time.Minute), LogPath: second,
			})
		})

		var order []string
		for _, e := range parseSSE(body) {
			switch e.Name {
			case "run":
				order = append(order, "run")
			case "":
				order = append(order, decodeLine(t, e).Arg)
			}
		}
		want := []string{"first run", "late first run", "run", "reply"}
		if diff := cmp.Diff(want, order); diff != "" {
			t.Errorf("stream order mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("leaves the run alone when the client leaves", func(t *testing.T) {
		t.Parallel()
		logPath := filepath.Join(t.TempDir(), "run.jsonl")
		appendLines(t, logPath, jsonToolLine("still running"))
		store, _ := runStore(t, logPath, testNow)

		streamBatches(t, store, logStreamPath(0), eventStream, 1, func(_ int, body string) {
			if !strings.Contains(body, "still running") {
				t.Error("client disconnected before the first stream event was flushed")
			}
		})

		runs, err := store.LatestRunsByTicket(t.Context())
		if err != nil {
			t.Fatalf("LatestRunsByTicket: %v", err)
		}
		run := runs[logTicket]
		if run.Outcome.IsSome() || run.EndedAt.IsSome() {
			t.Errorf("a disconnected reader disposed of the run: outcome=%v ended=%v", run.Outcome, run.EndedAt)
		}
		if run.Pgid != option.Some(4242) {
			t.Errorf("a disconnected reader changed the pgid: %v", run.Pgid)
		}
	})
}
