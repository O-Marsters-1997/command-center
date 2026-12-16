package register

import (
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/O-Marsters-1997/command-center/apps/server"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/reconcile/derive"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/services/usage"
)

type subcommand = func(ctx context.Context, logger *slog.Logger, env config.Env, args []string) error

func Commands() map[string]subcommand {
	return map[string]subcommand{
		"tick":    tick,
		"request": request,
		"import":  importFeature,
	}
}

func Seams() server.Seams {
	return server.Seams{Validate: SandboxValidate, RemoteOf: SandboxRemote, WrapHarness: WrapHarness}
}

func tick(ctx context.Context, logger *slog.Logger, env config.Env, args []string) (err error) {
	flags := flag.NewFlagSet("tick", flag.ContinueOnError)
	count := flags.Int("count", 1, "number of ticks to run")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse tick flags: %w", err)
	}

	instance, err := server.New(logger, env, Seams())
	if err != nil {
		return fmt.Errorf("start app: %w", err)
	}
	defer func() { err = errors.Join(err, instance.Close()) }()

	for range *count {
		if err := instance.RunOnce(ctx); err != nil {
			return fmt.Errorf("run tick: %w", err)
		}
	}
	return saveLastObservation(instance, env)
}

func importFeature(ctx context.Context, logger *slog.Logger, env config.Env, args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: cc import <feature> [owner/name]")
	}
	var repo string
	if len(args) == 2 {
		repo = args[1]
	}

	err := server.WithReconcile(ctx, env, logger, func(
		_ config.Config, rec *reconcile.Module, _ *usage.Module,
	) error {
		if _, err := rec.Queue(ctx, reconcile.VerbRequest{
			Ticket: args[0], Verb: derive.VerbImport, Payload: repo, At: time.Now(),
		}); err != nil {
			return fmt.Errorf("queue import for %s: %w", args[0], err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("queue import: %w", err)
	}
	return nil
}

func request(
	ctx context.Context, logger *slog.Logger, env config.Env, args []string,
) (err error) {
	flags := flag.NewFlagSet("request", flag.ContinueOnError)
	origin := flags.String("origin", "", "Origin header to send (default: the server's own URL)")
	form := flags.String("form", "", "url-encoded body to post as application/x-www-form-urlencoded")
	jsonBody := flags.String("json", "", "body to post as application/json")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse request flags: %w", err)
	}
	rest := flags.Args()
	if len(rest) != 2 || (*form != "" && *jsonBody != "") {
		return errors.New("usage: cc request [-origin url] [-form body | -json body] <method> <path>")
	}
	method, path := rest[0], rest[1]

	spec := requestSpec{method: method, path: path, form: *form, json: *jsonBody, origin: *origin}
	app, err := server.Attach(logger, env, Seams())
	if err != nil {
		return fmt.Errorf("attach app: %w", err)
	}
	defer func() { err = errors.Join(err, app.Close()) }()
	if err := app.Connect(ctx); err != nil {
		return fmt.Errorf("connect app: %w", err)
	}
	if err := publishLastObservation(ctx, app, env); err != nil {
		return err
	}
	if err := send(ctx, app.Handler(), spec); err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	return nil
}

func observationPath(env config.Env) (string, error) {
	dir, err := config.ResolveDataDir(env)
	if err != nil {
		return "", fmt.Errorf("resolve data dir: %w", err)
	}
	return filepath.Join(dir, "e2e-observation.gob"), nil
}

func saveLastObservation(app *server.App, env config.Env) error {
	latest, ok := app.Board().Latest()
	if !ok {
		return nil
	}
	path, err := observationPath(env)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(latest.Frame.Input.Obs); err != nil {
		return fmt.Errorf("encode observation: %w", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write observation: %w", err)
	}
	return nil
}

func publishLastObservation(ctx context.Context, app *server.App, env config.Env) error {
	path, err := observationPath(env)
	if err != nil {
		return err
	}
	var obs derive.Observation
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read observation: %w", err)
	default:
		if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(&obs); err != nil {
			return fmt.Errorf("decode observation: %w", err)
		}
	}
	rec := app.Reconcile()
	frame, err := rec.Frame(ctx, time.Now(), obs, obs)
	if err != nil {
		return fmt.Errorf("derive frame: %w", err)
	}
	if err := app.Board().Publish(ctx, frame); err != nil {
		return fmt.Errorf("publish frame: %w", err)
	}
	return nil
}

type requestSpec struct {
	method, path, form, json, origin string
}

func send(
	ctx context.Context, handler http.Handler, spec requestSpec,
) (err error) {
	method, path, form, origin := spec.method, spec.path, spec.form, spec.origin
	server := httptest.NewServer(handler)
	defer server.Close()

	var body io.Reader
	contentType := "application/x-www-form-urlencoded"
	switch {
	case spec.json != "":
		body, contentType = strings.NewReader(spec.json), "application/json"
	case form != "":
		body = strings.NewReader(form)
	}
	req, err := http.NewRequestWithContext(ctx, method, server.URL+path, body)
	if err != nil {
		return fmt.Errorf("build %s %s request: %w", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	// No default: http.CrossOriginProtection allows a request carrying neither Origin nor
	// Sec-Fetch-Site, which is what a real non-browser client sends.
	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	// http.Client follows a 303 by default.
	client := *server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send %s %s: %w", method, path, err)
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()

	if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
		return fmt.Errorf("print %s %s response: %w", method, path, err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("%s %s: %s", method, path, resp.Status)
	}
	return nil
}
