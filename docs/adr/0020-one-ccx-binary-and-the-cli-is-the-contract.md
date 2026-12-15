# 20. One `ccx` binary, and the CLI is the contract

**Date:** 2026-12-14 · **Status:** accepted

## Context

Command Centre shipped two binaries: `cc`, the daemon run from a checkout, and `ccx`, a thin HTTP
client for the Herdr mods. Nothing kept the daemon running, Herdr probed a port to tell "off" from
"broken", and an installed `cc` would shadow the C compiler. Agents had no surface of their own.

The server binds `127.0.0.1`, and Caddy over a tailnet is the only path from outside. A login guarded
one owner on a network that already limits who can connect.

## Decision

- **One binary, `ccx`.** `ccx serve` is the daemon: the loop, the store and HTTP. Every other
  subcommand is an HTTP client of the running daemon and never opens the store.
- **launchd keeps the daemon alive.** `ccx service install|start|stop|restart` manages a LaunchAgent.
  `just install` builds from a clean `origin/main` with the assets embedded, copies the binary into
  `~/.local/bin` and restarts the service. Worktree development runs `ccx demo` through `just web-dev`,
  never a second real daemon.
- **Config lives in the data dir.** The daemon and clients read `<data dir>/config.toml`, with every
  key defaulted in code. The repo's `cc/config.toml` is a sample.
- **Postgres absence is a state, not a crash.** `ccx serve` starts HTTP first and retries Postgres
  with backoff, and clients see "waiting".
- **The CLI is the contract for every client except the browser.** Herdr and operator agents use
  `ccx <command> --json`. `/api` is internal. CLI commands read views built for non-browser clients,
  which derive nothing ([ADR 10](0010-only-derive-derives.md)). `ccx schema <command>` prints each
  output's JSON Schema, and a golden test per command pins it.
- **Anything the UI can do, `ccx` can do**, addressed by a ticket's URL or Handle. Verbs only queue
  intents ([ADR 8](0008-the-loop-owns-reconciled-state.md)). State that exists only for the browser,
  such as the last-visit stamp, is exempt.
- **Only operator agents drive `ccx`.** Agents the daemon spawns for a factory step are denied it:
  the harness's permissions refuse the command, and `ccx` itself refuses when it finds the marker
  the daemon sets in a spawned run's environment.
- **Clients follow changes by long-poll on the Frame's seq.** `ccx verb --wait` blocks until a Frame
  reflects the intent or the daemon refuses it.
- **States are explicit.** Exit codes: 0 ok, 1 usage, 2 daemon down, 3 waiting for Postgres, 4
  refused. With `--json`, errors print `{error, code}` on stdout.
- **No login.** Every route serves without a cookie, and cross-origin POSTs are refused. Exposing the
  daemon beyond a trusted network is the operator's decision, and needs a gate in front.
- **One control plane.** A second machine will be an execution target of this daemon, never a peer
  with its own store.

## Consequences

A single install replaces a checkout, a compose command and a symlink. Every new UI intent needs a
`ccx` command beside it. Shelling out costs one process per long-poll or verb, accepted until measured.
Logs go to stderr through one injected `slog` logger, and output the user asked for goes to a writer.
