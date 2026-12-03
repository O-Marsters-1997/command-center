package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const streamHeartbeat = 15 * time.Second

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) error {
	events, cancel := s.hub.Subscribe()
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher := http.NewResponseController(w)
	if _, err := io.WriteString(w, ": connected\n\n"); err != nil {
		return nil
	}
	if err := flushStream(flusher); err != nil {
		return streamEnd(err)
	}

	heartbeat := time.NewTicker(s.heartbeat)
	defer heartbeat.Stop()
	for {
		var frame string
		select {
		case <-r.Context().Done():
			return nil
		case <-heartbeat.C:
			frame = ": heartbeat\n\n"
		case event, ok := <-events:
			if !ok {
				return nil
			}
			data, err := json.Marshal(event)
			if err != nil {
				return fmt.Errorf("encode stream event: %w", err)
			}
			frame = "data: " + string(data) + "\n\n"
		}
		if _, err := io.WriteString(w, frame); err != nil {
			return nil
		}
		if err := flushStream(flusher); err != nil {
			return streamEnd(err)
		}
	}
}

var errClientGone = errors.New("client went away")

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

func streamEnd(err error) error {
	if errors.Is(err, errClientGone) {
		return nil
	}
	return err
}
