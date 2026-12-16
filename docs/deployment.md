# Deployment

## Running the daemon

`just install` builds `ccx` from a clean `origin/main` with the web assets embedded, copies it into
`~/.local/bin` and restarts the service. `ccx service install|start|stop|restart` manages the
LaunchAgent that keeps `ccx serve` alive
([ADR 20](adr/0020-one-ccx-binary-and-the-cli-is-the-contract.md)). `ccx status` reports whether the
daemon is up, down or waiting for Postgres.

## What Caddy does

The checked-in `Caddyfile` (repo root) terminates TLS on `$CC_DOMAIN` and reverse-proxies
everything to `127.0.0.1:7777`, the port the daemon binds by default
(`apps/server/internal/config/config.go`, `defaultPort`). Caddy's automatic HTTPS is the whole TLS
story: no certificate handling, no bind-address config and no proxy-header code live in the daemon.
The daemon always binds `127.0.0.1`, so Caddy is the only thing that listens on a public interface.

The daemon answers only requests whose `Host` is `localhost`, `127.0.0.1`, `[::1]` or the Caddy
domain, on any port, and refuses the rest with 421 so a DNS-rebound page cannot reach it. It reads
the domain from the `domain` key in `<data dir>/config.toml`, else from `CC_DOMAIN`. launchd does not
pass a shell's environment to `ccx serve`, so set the key on a machine running the LaunchAgent.

## The daemon never trusts the proxy

Nothing in the daemon reads `X-Forwarded-For` or `RemoteAddr`, and there is no login: it trusts the
network it is reached on ([ADR 20](adr/0020-one-ccx-binary-and-the-cli-is-the-contract.md)). The
Caddyfile carries no `X-Forwarded-*` header configuration, because nothing on the other end would
read it.

## Out of scope

Caddy secures the transport between a browser and the daemon. It does not touch:

- **Postgres.** Still `cc:cc` with `sslmode=disable` (`apps/server/internal/config/statedir.go`,
  `defaultDatabaseURL`). Fine on loopback-only Postgres, and not fine if Postgres itself is ever
  exposed off the box.
- **The data dir.** It holds GitHub credentials and repo checkouts on disk, unencrypted.
- **The SSH surface.** Whatever SSH exposure the host already has is untouched.

Putting a Caddyfile in front of the daemon is not a claim that the box is hardened. Whoever can
reach the Caddy port can drive Command Centre, so expose it only on a network you trust, such as a
tailnet.
