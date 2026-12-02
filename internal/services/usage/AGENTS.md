# Usage service

Records rate-limit readings and the spend intervals they close, and answers what the shells need
for gauges, the pause check and the weekly fit.

## Interface

- `Module`, built with `New(pool, logger)` or `Build(Deps)`.
- `RecordRun(ctx, readings, projectsDir)` records a finished run's readings and the intervals
  they close, weighing transcripts at reading time because the claude CLI prunes them later.
- `RecordStatusline(ctx, readings)` records only the readings that differ from the latest per window.
- `Prune(ctx, now)` deletes at most one batch per owned table past retention (readings 90d,
  intervals 14d) and keeps each window's newest reading.
- `Spend(ctx, now)` returns the latest reading per window, the seven-day fit (windows below
  `spend.MinSamples` omitted) and cc's own runs' cost per window span.
- `web/view` reads `Spend` for the gauges and the insights scope; no writer is wired yet. The loop is the only writer of reconciled state
  ([ADR 9](../../../docs/adr/0009-the-loop-owns-reconciled-state.md)), so later tickets wire the
  writers through it.

## Owned tables

`utilization_readings` and `utilization_intervals`. The service also read-joins `runs`
(`CCCostSince`); the writer of `runs` stays in `internal/store`.

Core `PlanInput` still reads `utilization_readings` until phase 4, and the core copies of the
remaining queries stay until the tickets that move their callers delete them.

## Invariants

- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`usage-store-private`, `usage-sqlc-in-store`).
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`). Shells import it.
- `derive/` holds the fit, interval and weight rules and stays pure (`usage-pure`: standard library,
  `plan/spend` and `plan/agentlog` only, no SQL, exec or HTTP). `spend.Result` and `spend.MinSamples`
  stay in `plan/spend`; this package records, fetches and calls `derive`.

## Verify

```sh
go test ./internal/services/usage/... && just lint
```
