package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/O-Marsters-1997/command-center/internal/plan"
	"github.com/O-Marsters-1997/command-center/internal/store"
	"github.com/O-Marsters-1997/command-center/internal/web/view"
)

type statusError struct {
	status int
	err    error
}

func (e statusError) Error() string { return e.err.Error() }
func (e statusError) Unwrap() error { return e.err }

func Errorf(status int, format string, args ...any) error {
	return statusError{status: status, err: fmt.Errorf(format, args...)}
}

var statusMap = []struct {
	target  error
	status  int
	message string
}{
	{store.ErrProjectExists, http.StatusConflict, "a project with that name already exists"},
	{store.ErrNotFound, http.StatusNotFound, "not found"},
	{store.ErrInvalidProject, http.StatusBadRequest, "invalid project"},
	{view.ErrSessionNotFound, http.StatusNotFound, "no such session"},
	{view.ErrNoLocalTip, http.StatusNotFound, "ticket has no local tip"},
	{view.ErrNoSuchLine, http.StatusBadRequest, "no such diff line"},
	{plan.ErrUnknownTicket, http.StatusBadRequest, "unknown ticket"},
	{view.ErrInvalidInput, http.StatusBadRequest, "invalid request"},
}

func Classify(err error) (status int, message string) {
	if se, ok := errors.AsType[statusError](err); ok {
		return se.status, se.Error()
	}
	for _, m := range statusMap {
		if errors.Is(err, m.target) {
			return m.status, m.message
		}
	}
	if store.Unreachable(err) {
		return http.StatusServiceUnavailable, "database unreachable"
	}
	return http.StatusInternalServerError, "internal error"
}

func Handle(logger *slog.Logger, fn func(http.ResponseWriter, *http.Request) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			if err := r.ParseForm(); err != nil {
				status, message := Classify(Errorf(http.StatusBadRequest, "malformed form: %w", err))
				http.Error(w, message, status)
				return
			}
		}
		err := fn(w, r)
		if err == nil {
			return
		}
		status, message := Classify(err)
		if status >= http.StatusInternalServerError {
			logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		}
		http.Error(w, message, status)
	})
}
