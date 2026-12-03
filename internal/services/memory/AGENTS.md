# Memory service

Records machine memory samples with the per-process breakdown by run, and answers the peaks the
memory chart and run badges read.

## Interface

| Method                            | Caller        |
| --------------------------------- | ------------- |
| `RecordSample(ctx, sample)`       | loop only     |
| `Prune(ctx, now)`                 | loop only     |
| `Peaks(ctx, window)`              | any           |
| `Processes(ctx, sampleID)`        | any           |
| `RunPeaks(ctx, runs)`             | any           |

- `Module`, built with `New(pool, logger)` or `Build(Deps)`.
- `RecordSample` writes a sample and its processes in one transaction. The loop is the only writer
  of reconciled state ([ADR 9](../../../docs/adr/0009-the-loop-owns-reconciled-state.md)).
- `Prune` deletes at most one batch of samples past seven days of retention.
- `Peaks` returns the highest-used sample per `window.Step()` bucket.
- `RunPeaks` returns each run's peak summed RSS and the machine total at that sample.

`web/view` reads `Peaks`, `Processes` and `RunPeaks`. `/api/memory` and the chart builder stay in
`web/view` until phase 7, because they label runs from the board frame. The core copy of the write
query stays until the ticket that moves the loop's caller deletes it. `derive/` holds the
pure types and window maths; the root aliases what `loop` and `web/view` read.

## Owned tables

`memory_samples` and `memory_processes` (cascades from samples). Read-joins none.

## Invariants

- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`memory-store-private`, `memory-sqlc-in-store`).
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`). Callers import the service root (`memory-via-root`).

## Verify

```sh
go test ./internal/services/memory/... && just lint
```
