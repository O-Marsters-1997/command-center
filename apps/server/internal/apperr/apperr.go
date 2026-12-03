package apperr

import (
	"errors"
	"net/http"
)

type Kind int

const (
	KindInvalid Kind = iota + 1
	KindNotFound
	KindConflict
	KindUnavailable
)

func (k Kind) Status() int {
	switch k {
	case KindInvalid:
		return http.StatusBadRequest
	case KindNotFound:
		return http.StatusNotFound
	case KindConflict:
		return http.StatusConflict
	case KindUnavailable:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

type kinded struct {
	kind Kind
	msg  string
}

func (e *kinded) Error() string { return e.msg }

func Invalid(msg string) error     { return &kinded{KindInvalid, msg} }
func NotFound(msg string) error    { return &kinded{KindNotFound, msg} }
func Conflict(msg string) error    { return &kinded{KindConflict, msg} }
func Unavailable(msg string) error { return &kinded{KindUnavailable, msg} }

func StatusFor(err error) (status int, ok bool) {
	k, ok := errors.AsType[*kinded](err)
	if !ok {
		return 0, false
	}
	return k.kind.Status(), true
}

func MessageFor(err error) string {
	k, ok := errors.AsType[*kinded](err)
	if !ok {
		return ""
	}
	return k.msg
}
