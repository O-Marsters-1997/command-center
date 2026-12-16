package transcripts

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/harness/claude/agentlog"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/handlers"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
)

const logPollInterval = 250 * time.Millisecond

var errClientGone = errors.New("client went away")

func (m *Module) serveLog(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ticketURL := r.PathValue("ticket")
	offset, err := queryOffset(r, "from")
	if err != nil {
		return fmt.Errorf("load query offset: %w", err)
	}
	if resumed, err := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64); err == nil && resumed >= 0 {
		offset = resumed
	}
	afterRecord, err := queryOffset(r, "records")
	if err != nil {
		return fmt.Errorf("load query offset: %w", err)
	}
	mode := ParseLogFilter(r.URL.Query().Get("log"))

	path, err := m.latestRunLog(ctx, ticketURL)
	if reconcile.Unreachable(err) {
		return fmt.Errorf("%w: %w", apperr.Unavailable("database unreachable"), err)
	}
	if err != nil {
		return fmt.Errorf("load latest run log: %w", err)
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher := http.NewResponseController(w)

	follow := logFollow{
		TicketURL: ticketURL, Path: path, Offset: offset, AfterRecord: afterRecord, Mode: mode,
	}
	err = m.followLog(ctx, w, flusher, follow)
	switch {
	case err == nil, errors.Is(err, errClientGone), errors.Is(err, context.Canceled):
		return nil
	}
	m.logger.Warn("stream ticket log", "ticket", ticketURL, "err", err)
	_, err = io.WriteString(w, "event: error\ndata: the log could not be read\n\n")
	if err == nil {
		err = writeEnd(w, flusher)
	}
	if errors.Is(err, errClientGone) {
		return nil
	}
	return err
}

type logFollow struct {
	TicketURL   string
	Path        string
	Offset      int64
	AfterRecord int64
	Mode        LogFilter
}

func (m *Module) followLog(ctx context.Context, w io.Writer, flusher *http.ResponseController, f logFollow) error {
	var tail agentlog.Tail
	for {
		path, err := m.latestRunLog(ctx, f.TicketURL)
		if err != nil {
			return fmt.Errorf("load latest run log: %w", err)
		}
		if path != f.Path {
			if err := sendLines(w, &tail, &f); err != nil {
				return fmt.Errorf("drain previous run log: %w", err)
			}
			resumed := f.Path != ""
			f.Path, f.Offset, tail = path, 0, agentlog.Tail{}
			if resumed {
				if err := writeRunBoundary(w); err != nil {
					return fmt.Errorf("write run boundary: %w", err)
				}
			}
		}
		if err := sendLines(w, &tail, &f); err != nil {
			return fmt.Errorf("send lines: %w", err)
		}
		if err := m.sendRecords(ctx, w, &f); err != nil {
			return fmt.Errorf("send records: %w", err)
		}
		if err := flushStream(flusher); err != nil {
			return fmt.Errorf("flush stream: %w", err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("follow run log: %w", ctx.Err())
		case <-time.After(logPollInterval):
		}
	}
}

func (m *Module) latestRunLog(ctx context.Context, ticketURL string) (string, error) {
	path, _, err := m.rec.LatestRunLog(ctx, ticketURL)
	if errors.Is(err, reconcile.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read latest run log for %s: %w", ticketURL, err)
	}
	return path, nil
}

func queryOffset(r *http.Request, key string) (int64, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return 0, handlers.Errorf(http.StatusBadRequest, "%s %q is not a non-negative integer", key, raw)
	}
	return n, nil
}

func writeEnd(w io.Writer, flusher *http.ResponseController) error {
	if _, err := io.WriteString(w, "event: end\ndata:\n\n"); err != nil {
		return fmt.Errorf("%w: %w", errClientGone, err)
	}
	return flushStream(flusher)
}

func flushStream(flusher *http.ResponseController) error {
	err := flusher.Flush()
	if err == nil {
		return nil
	}
	if errors.Is(err, http.ErrNotSupported) {
		return fmt.Errorf("flush stream: %w", err)
	}
	return fmt.Errorf("%w: %w", errClientGone, err)
}

func (m *Module) sendRecords(ctx context.Context, w io.Writer, f *logFollow) error {
	err := m.rec.EachTicketEvent(ctx, f.TicketURL, f.AfterRecord, func(record reconcile.Event) error {
		f.AfterRecord = record.ID
		event := RecordOf(record)
		if !RecordShown(record) || !EventShown(f.Mode, event) {
			return nil
		}
		if err := writeLine(w, f.Offset, LineOf(event)); err != nil {
			return fmt.Errorf("write record %d: %w", record.ID, err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("read ticket events for %s: %w", f.TicketURL, err)
	}
	return nil
}

func sendLines(w io.Writer, tail *agentlog.Tail, follow *logFollow) (err error) {
	path, mode := follow.Path, follow.Mode
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open log %s: %w", path, err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close log %s: %w", path, closeErr))
		}
	}()

	if _, err := f.Seek(follow.Offset, io.SeekStart); err != nil {
		return fmt.Errorf("seek log %s: %w", path, err)
	}
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read log %s: %w", path, err)
		}
		follow.Offset += int64(len(line))

		for _, event := range tail.Read([]byte(strings.TrimRight(line, "\r\n"))) {
			if !EventShown(mode, event) {
				continue
			}
			logLine := LineOf(event)
			isCommand := event.Kind == agentlog.Cmd || event.Kind == agentlog.Commit
			logLine.Replace = isCommand && event.Done && event.CallID != "" && mode != LogFails
			if err := writeLine(w, follow.Offset, logLine); err != nil {
				return fmt.Errorf("write log line: %w", err)
			}
		}
	}
}

func writeLine(w io.Writer, id int64, line LogLine) error {
	data, err := json.Marshal(handlers.EmptySlices(line))
	if err != nil {
		return fmt.Errorf("encode log line: %w", err)
	}
	if _, err := fmt.Fprintf(w, "id: %d\ndata: %s\n\n", id, data); err != nil {
		return fmt.Errorf("%w: %w", errClientGone, err)
	}
	return nil
}

func writeRunBoundary(w io.Writer) error {
	if _, err := io.WriteString(w, "event: run\ndata: {}\n\n"); err != nil {
		return fmt.Errorf("%w: %w", errClientGone, err)
	}
	return nil
}
