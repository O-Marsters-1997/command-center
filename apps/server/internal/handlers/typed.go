package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/apperr"
)

func Serve[Req, Res any](
	logger *slog.Logger,
	decode func(*http.Request) (Req, error),
	call func(context.Context, Req) (Res, error),
	respond func(http.ResponseWriter, *http.Request, Res) error,
) http.Handler {
	return Handle(logger, ServeFunc(decode, call, respond))
}

func ServeFunc[Req, Res any](
	decode func(*http.Request) (Req, error),
	call func(context.Context, Req) (Res, error),
	respond func(http.ResponseWriter, *http.Request, Res) error,
) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		req, err := decode(r)
		if err != nil {
			return err
		}
		res, err := call(r.Context(), req)
		if err != nil {
			return err
		}
		return respond(w, r, res)
	}
}

func View[Q, Out any](logger *slog.Logger, fn func(ctx context.Context, q Q) (Out, error)) http.Handler {
	return Handle(logger, ViewFunc(fn))
}

func ViewFunc[Q, Out any](
	fn func(ctx context.Context, q Q) (Out, error),
) func(http.ResponseWriter, *http.Request) error {
	return ServeFunc(
		func(r *http.Request) (Q, error) { return decodeFields[Q](r, "query", r.URL.Query()) },
		fn,
		func(w http.ResponseWriter, r *http.Request, out Out) error { return WriteView(w, r, out) },
	)
}

func Form[In, Out any](logger *slog.Logger, fn func(ctx context.Context, in In) (Out, error)) http.Handler {
	return Handle(logger, FormFunc(fn))
}

func FormFunc[In, Out any](
	fn func(ctx context.Context, in In) (Out, error),
) func(http.ResponseWriter, *http.Request) error {
	return ServeFunc(
		DecodeForm[In],
		fn,
		func(w http.ResponseWriter, _ *http.Request, out Out) error { return WriteJSON(w, out) },
	)
}

func DecodeForm[In any](r *http.Request) (In, error) { return decodeFields[In](r, "form", r.Form) }

func decodeFields[T any](r *http.Request, tagKey string, values url.Values) (T, error) {
	var t T
	if vs, ok := any(&t).(*url.Values); ok {
		*vs = values
		return t, nil
	}
	v := reflect.ValueOf(&t).Elem()
	if v.Kind() != reflect.Struct {
		return t, nil
	}
	for i := range v.NumField() {
		field := v.Type().Field(i)
		var raw []string
		var name string
		var required bool
		if name = field.Tag.Get("path"); name != "" {
			raw = []string{r.PathValue(name)}
		} else if tag := field.Tag.Get(tagKey); tag != "" {
			var opts string
			name, opts, _ = strings.Cut(tag, ",")
			required = opts == "required"
			raw = values[name]
		} else {
			continue
		}
		if err := setField(v.Field(i), name, raw, required); err != nil {
			return t, err
		}
	}
	return t, nil
}

func setField(dst reflect.Value, name string, raw []string, required bool) error {
	if dst.Kind() == reflect.Slice {
		dst.Set(reflect.ValueOf(raw).Convert(dst.Type()))
		return nil
	}
	var s string
	if len(raw) > 0 {
		s = raw[0]
	}
	if dst.CanInt() {
		if s == "" && !required {
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("decode %s: %w", name, apperr.Invalid(fmt.Sprintf("%s %q is not a number", name, s)))
		}
		dst.SetInt(n)
		return nil
	}
	if dst.Kind() == reflect.Bool {
		dst.SetBool(s == "1" || s == "true")
		return nil
	}
	if dst.Kind() != reflect.String {
		return fmt.Errorf("decode %s: unsupported kind %s", name, dst.Kind())
	}
	dst.SetString(s)
	return nil
}
