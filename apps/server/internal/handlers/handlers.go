package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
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

func Classify(err error) (status int, message string) {
	if se, ok := errors.AsType[statusError](err); ok {
		return se.status, se.Error()
	}
	if status, ok := apperr.StatusFor(err); ok {
		return status, apperr.MessageFor(err)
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
