package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/O-Marsters-1997/command-center/internal/web/view"
)

const apiPrefix = "/api"

func isAPI(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, apiPrefix+"/") }

func respondView(w http.ResponseWriter, r *http.Request, tmpl string, vm any) error {
	if isAPI(r) {
		return writeView(w, r, vm)
	}
	return renderHTML(w, tmpl, vm)
}

func writeView(w http.ResponseWriter, r *http.Request, vm any) error {
	body, err := encodeJSON(vm)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("Cache-Control", "no-cache")
	if matchesETag(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	h.Set("Content-Type", "application/json")
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write view model: %w", err)
	}
	return nil
}

func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	return buf.Bytes(), nil
}

func matchesETag(header, etag string) bool {
	for candidate := range strings.SplitSeq(header, ",") {
		candidate = strings.TrimPrefix(strings.TrimSpace(candidate), "W/")
		if candidate == "*" || candidate == etag {
			return true
		}
	}
	return false
}

func writeUnreachable(w http.ResponseWriter) error {
	body, err := encodeJSON(view.UnreachableBanner())
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write unreachable banner: %w", err)
	}
	return nil
}

func (s *Server) handleKeymap(w http.ResponseWriter, r *http.Request) error {
	return writeView(w, r, view.Keymap)
}
