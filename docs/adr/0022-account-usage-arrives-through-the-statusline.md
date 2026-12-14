# 22. Account usage arrives through the statusline

**Date:** 2026-11-16 · **Status:** accepted

## Context

The rail and Insights meters read rate-limit windows from `utilization_readings`, and the only
writer was the loop at run disposition, parsing `rate_limit_event` lines from the app's own run logs.
Usage from interactive Claude sessions outside the app was never read, so with no finished runs the
meters showed a stale or empty account.

Claude Code passes its statusline command a JSON payload on stdin. In 2.1.325 it carries
`rate_limits.five_hour` and `rate_limits.seven_day`, each with `used_percentage` (0 to 100) and
`resets_at` (Unix seconds), taken from the account's real usage.

## Decision

- `ccx record-usage` reads one statusline payload on stdin and POSTs it to the Daemon
  ([ADR 36](0036-one-ccx-binary-and-the-cli-is-the-contract.md)). The Daemon turns each window into
  an `agentlog.Reading` stamped with the time it was received, and writes it through
  `Store.RecordReadings`, which dedupes on `(at, window)`, beside the loop's run-disposition writer.
  The receive time never repeats, so the Daemon first drops a reading whose utilization and reset
  time equal the latest stored one, keeping the table to real changes.
- The user wires it into their statusline command. The app installs nothing.
- It swallows its own errors, logs them to stderr and exits 0, so it never breaks the statusline.
  It gives up after three seconds. A reading sent while the Daemon is down is dropped, not spooled:
  the next statusline refresh replaces it.
- The app polls nothing. Readings arrive only while a Claude session runs, and the meters keep
  showing the last one, aged, between sessions.
- A payload without `rate_limits` writes nothing. A loop-spawned probe run would cost tokens per
  probe and is not built.

## Consequences

The gauges track real account usage whenever any Claude session is open and the Daemon is up. Each
invocation is one local HTTP request, which is the cost of a statusline refresh. A CLI release that
renames the payload fields stops the feed silently except for the stderr line, so
`ParseStatusline` is the one place to follow it.
