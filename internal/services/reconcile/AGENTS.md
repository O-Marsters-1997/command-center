# Reconcile service

The facade over the reconciled state the loop owns: tickets, intents, runs and the facts `plan`
derives from. This is a strangler: the module wraps `internal/store` and `internal/plan` today
(`derive.*` are aliases of `plan` types) and takes the SQL over ticket by ticket
(phase 4 of the migration). `Derive` stays a pure function the loop calls against in-memory tick
state; `Load` replaces `store.PlanInput`.

## Interface (frozen)

`New(pool, workflows)` or `Build(Deps)`. **Caller** is who may call it: `anyone` or `loop` only
([ADR 9](../../../docs/adr/0009-the-loop-owns-reconciled-state.md)).

| Method | Caller | Implemented by |
|---|---|---|
| `Routes(mux)` | app | #1441 (empty) |
| `Load(ctx) (derive.Input, error)` | anyone | #1441, wraps `PlanInput` |
| `Queue(ctx, VerbRequest) (int64, error)` | anyone | #1441, wraps `QueueVerbIntent` |
| `PendingIntents(ctx, verb) ([]derive.Intent, error)` | loop | #1441, wraps `PendingVerbIntents` |
| `Tickets(ctx) ([]Ticket, error)` | anyone | #1441 |
| `LatestRunsByTicket(ctx)` | anyone | #1441 |
| `LastError(ctx)` | anyone | #1441 |
| `LastObservation(ctx)` | anyone | #1441 |
| `Consume(ctx, id, Consumption) error` | loop | #1443 |
| `Absorb(ctx, Absorption) error` | loop | #1444 |
| `RecordSpawn(ctx, Spawn) error` | loop | #1445 |
| `RecordDisposition(ctx, Disposition) error` | loop | #1445 |
| `RecordPush(ctx, Push) error` | loop | #1446 |
| `RecordRefreshConflict(ctx, RefreshConflict) error` | loop | #1446 |
| `ApplyLaunches(ctx, now) error` | loop | #1447 |
| `Withdraw(ctx, ticket, now, merged) ([]derive.RunID, error)` | loop | #1447 |
| `AppendEvent(ctx, Event) error` | loop | #1448 |
| `RecordTickError(ctx, at, msg) error` | loop | #1448 |
| `PruneHistory(ctx, now) error` | loop | #1448 |
| `RunBaseline(ctx, derive.RunID) (string, error)` | anyone | #1445 |
| `PassRuns(ctx)` | anyone | #1445 |

Methods whose ticket has not landed return `ErrNotImplemented`.

## Where the plan's brief changed

- `New` takes `map[string]derive.Workflow`: `config.Workflows` is a function, not a type.
- `Queue` takes the store's `VerbRequest` and returns the intent id: a `derive.Intent` has no
  queue time or `QueuedBy`. Launch intents queue through `ApplyLaunches`' own path.
- `PendingIntents(verb)` is the per-verb read; the all-verbs map stays inside `Load`.
- `Withdraw` takes `now` and `merged`, and returns the runs it ended, as `store.WithdrawTicket` does.
- `PruneHistory` is added. **Decision:** reconcile owns it, and `RecordDisposition`. The first
  prunes consumed intents and tick errors (reconcile) plus memory samples, which the memory
  service takes over with its own `Prune` when it lands. The second writes a run and its intent
  outcome, both reconcile tables.
- Not on the facade, staying on `store` for later services: `repos` (`Repos`, `UpsertRepo`,
  `SetRepoState`, `ImportRepoTickets`, `RecordImportRefusal`, `Projects`, `LastImportError`),
  `memory` and `review`.

## Owned tables

`tickets`, `intents`, `runs`, `sessions`, `events`, `pushes`, `conflict_paths`, `launches`,
`launch_members`, `run_requests` and `meta`. Until their tickets land the SQL lives in
`internal/store`.

## Verify

```sh
go test ./internal/services/reconcile/... && just lint
```
