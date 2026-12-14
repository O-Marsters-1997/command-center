# 36. One ccx binary, and the CLI is the contract

**Date:** 2026-12-14 · **Status:** accepted

## Context

Command Centre shipped two binaries. `cc` was the daemon, run with `go run` from the repo through
`just up && just run`. Its `open` and `record-usage` subcommands opened Postgres directly. `ccx` was a thin HTTP
client added later for the Herdr mods, installed as a symlink to the main checkout's `bin/ccx`.
Nothing kept the daemon running, so the Herdr mod offered a "copy start command" button and probed
port 7777 with `nc` to tell "off" from "broken" (herdr #81, where an older `cc` build without
`/api/inbox` read as off). An installed `cc` would also shadow the C compiler, because
`~/.local/bin` comes before `/usr/bin` on PATH. Agents had no surface of their own, and `ccx verb`
could only act on tickets that had an Attention.

## Decision

- **One binary, `ccx`.** `ccx serve` is the Daemon: the loop, the store and HTTP. Every other
  subcommand is an HTTP client of the running Daemon and never opens the store, `record-usage` and
  `open` included. `record-usage` POSTs with a short timeout and drops the reading if the Daemon
  is down, since the meters show the last reading, aged ([ADR 22](0022-account-usage-arrives-through-the-statusline.md)).
  The command tree is built on `urfave/cli`.
- **launchd keeps the Daemon alive.** `ccx service install|start|stop|restart` manages a
  LaunchAgent. `just install` builds from a clean origin/main with the assets embedded, copies the
  binary into `~/.local/bin` and restarts the service. Worktree development runs `ccx demo` through
  `just web-dev`, never a second real Daemon.
- **Config lives in the data dir.** The Daemon and clients read `<data dir>/config.toml` with every
  key defaulted in code, so they agree on the port. The repo's `cc/config.toml` is a sample.
- **Postgres absence is a state, not a crash.** `ccx serve` starts HTTP first and retries Postgres
  with backoff. Clients see a "waiting" state.
- **The CLI is the contract for every client except the browser.** Herdr and agents use
  `ccx <command> --json`. `/api` is internal, shared by the ccx client, the Daemon and the Solid
  app. CLI commands read views built for non-browser clients in `web/view`, never a Solid page's
  view model, and those views derive nothing ([ADR 13](0013-only-plan-derives.md)).
  `ccx schema <command>` prints the JSON Schema of each output, and a golden test per command pins
  it.
- **Anything the UI can do, ccx can do.** That covers every intent the UI queues plus the reads,
  addressed by a ticket's URL or its Handle. Verbs still only queue intents for the loop
  ([ADR 9](0009-the-loop-owns-reconciled-state.md)).
- **Only operator agents drive ccx.** Ticket agents the Daemon spawns are denied it in the
  app-owned settings file, and keep reaching CC through their transcript.
- **Clients follow changes by long-poll on the frame's seq.** Every read carries `seq` and accepts
  `--after`. A request whose `after` is beyond the current seq, as after a restart, is answered at
  once. `ccx verb --wait` blocks until a frame reflects the intent or the Daemon refuses it.
- **States are explicit.** `ccx status --json` reports up, down or waiting, plus the Daemon's and the
  client's build. Exit codes: 0 ok, 1 usage, 2 Daemon down, 3 waiting for Postgres, 4 refused. With
  `--json`, errors print `{error, code}` on stdout. A client warns on stderr when its build differs
  from the Daemon's.
- **One control plane.** The Daemon binds 127.0.0.1 with no login
  ([ADR 18](0018-cc-has-no-login.md)). A second machine will be an execution target of this Daemon,
  never a peer with its own store; its runner, transport and auth get their own design.

## Consequences

A single install replaces a repo checkout, a compose command and a symlink. Herdr loses `CC_REPO`,
the `nc` probe and its hand-copied types, in exchange for depending on an installed binary's exit
codes and schemas. Every new UI intent needs a ccx command alongside it. Shelling out costs one
process per long-poll or verb, which is accepted until measured. Adding `urfave/cli` touches
`go.mod`, which a human runs `go get` for.

The rejected alternatives were: clients that read the store directly (two writers, against ADR 9),
HTTP or MCP as the public surface (a second contract to version), a daemon started by the clients
or owned by Herdr (races, and the browser and agents lose it when Herdr quits), and a daemon per
machine (a `blocked_by` DAG cannot span stores).
