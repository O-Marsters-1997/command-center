# Reconcile service

The facade over the reconciled state the loop owns: tickets, intents, runs and the facts `derive`
derives from. This is a strangler: the module wraps `reconcile/store` and `derive` today
and takes the SQL over ticket by ticket
(phase 4 of the migration). `Derive` stays a pure function the loop calls against in-memory tick
state; `Load` replaces `store.PlanInput`.

## Interface (frozen)

`New(st, workflows)` or `Build(Deps)`. **Caller** is who may call it: `anyone` or `loop` only
([ADR 9](../../../docs/adr/0009-the-loop-owns-reconciled-state.md)).

| Method | Caller | Implemented by |
|---|---|---|
| `Routes(mux)` | app | #1441 (empty) |
| `Load(ctx) (derive.Input, error)` | anyone | #1441, wraps `PlanInput` |
| `Queue(ctx, VerbRequest) (int64, error)` | anyone | #1441, wraps `QueueVerbIntent` |
| `PendingIntents(ctx, verb) ([]derive.Intent, error)` | anyone | #1441, wraps `PendingVerbIntents` |
| `Tickets(ctx) ([]Ticket, error)` | anyone | #1441 |
| `LatestRunsByTicket(ctx)` | anyone | #1441 |
| `LastError(ctx)` | anyone | #1441 |
| `LastObservation(ctx)` | anyone | #1441 |
| `LastImportError(ctx) (ImportError, bool, error)` | anyone | #1480, wraps `LastImportError`; `ImportError` aliases `store.ImportError` |
| `Consume(ctx, id, Consumption) error` | loop | #1446 |
| `Absorb(ctx, Absorption) error` | loop | #1447 |
| `RecordSpawn(ctx, Spawn) error` | loop | #1448 |
| `RecordDisposition(ctx, Disposition) error` | loop | #1448 |
| `RecordPush(ctx, Push) error` | loop | #1448 |
| `RecordRefreshConflict(ctx, RefreshConflict) error` | loop | #1448 |
| `ApplyLaunches(ctx, now) error` | loop | #1446 |
| `Withdraw(ctx, ticket, now, merged) ([]derive.RunID, error)` | loop | #1446 |
| `AppendEvent(ctx, Event) error` | loop | #1447 |
| `RecordTickError(ctx, at, msg) error` | loop | #1447 |
| `PruneHistory(ctx, now) error` | loop | #1447 |
| `RunBaseline(ctx, derive.RunID) (string, error)` | anyone | #1448 |
| `PassRuns(ctx)` | anyone | #1448 |
| `QueueLaunch(ctx, LaunchRequest) error` | anyone | #1445 |
| `QueueEditTicket(ctx, EditRequest) error` | anyone | #1445 |
| `QueueTrack(ctx, repo, seedPath, at) (bool, error)` | anyone | #1445 |
| `PendingEditTicketIntents(ctx)`, `EditTicket(ctx, ticket, branch, blockedBy)` | loop | #1446 |
| `TrackPending(ctx, repo)`, `FeatureFirstLaunch(ctx, feature)` | anyone | #1443 |
| `RunDetails`, `SessionRunsForTicket`, `IntentHistory`, `Activities`, `MergedWithdrawnTicket`, `BoardTicketSpend` | anyone | #1444 |
| `WithdrawHeld`, `IntentConsumed`, `Events`, `LatestRunLog`, `Raise`, `RequestChanges` | anyone | #1445 |
| `ImportTickets(ctx, feature, repo, tickets, now)`, `RecordImportRefusal(ctx, feature, ticketURL, message, now)` | loop | #1481, wrap `ImportRepoTickets` and `RecordImportRefusal` |
| `ImportedTicket`, `FeatureConflictError`, `FeatureClosureError` | aliases of the `store` types | #1481 |
| `PushedTips(ctx) (map[derive.TicketURL]derive.SHA, error)` | anyone | #1501, wraps `LastPushedTips` |
| `Workflow`, `Step`, `StepRun`, `StepEvidence`, `AgentChoice`, `Effort`, `ResolveBrief`, `FollowUpPrompt`, `Compose*`, `PathMatch`, `PathPolicy`, `ClassifyPaths`, `DeniedPaths`, `ProtectedPaths`, `ProtectedSection`, `ProtectedLabel`, `RunSession`, `TickPeriod`, the `Event*` kinds, `ErrArmedDependent`, `DecodeFollowUpPayload` | aliases | #1501, `loopapi.go`: the loop reaches `workflow`, `delivery` and `store` names through the root |
| `PendingRunsAwaitingDisposition`, `RecordPrompt`, `RecordQuestion`, `InsertSessionRunSkeleton`, `InsertCutFailedRun` | loop | #1448 |

Methods whose ticket has not landed return `ErrNotImplemented`. Parameter types that name
`store` types are aliases (strangler); they become real structs when the SQL moves in, and the
blocked ticket that moves it updates this list. `Deps.Workflows` is held for the first ticket
that reads it. Tests pass a nil `*Module` to `view.NewReader` until a ticket calls it.

## Where the plan's brief changed

- `New` takes `map[string]derive.Workflow`: `config.Workflows` is a function, not a type.
- `Queue` takes the store's `VerbRequest` and returns the intent id: a `derive.Intent` has no
  queue time or `QueuedBy`. Launch, edit-ticket and track intents have their own `Queue*` methods.
- `New` takes the existing `*store.Store`, not a pool: it keeps `statement_timeout` and the
  connection cap, and avoids a second `database/sql` wrapper over the pgx pool.
- `Absorption` carries the observation, verdicts, checking-tick increments and resets, and disarms.
- `PendingIntents(verb)` is the per-verb read; the all-verbs map stays inside `Load`.
- `Withdraw` takes `now` and `merged`, and returns the runs it ended, as `store.WithdrawTicket` does.
- `PruneHistory` is added. **Decision:** reconcile owns it, and `RecordDisposition`. The first
  prunes consumed intents and tick errors (reconcile); memory samples are pruned by
  `memory.Prune` now. The second writes a run and its intent
  outcome, both reconcile tables.
- Not on the facade, staying on `store` for later services: `memory` and `review`. The `repos`
  entries are gone from `store`: `Repos`, `UpsertRepo`, `SetRepoState` and `Projects` live in
  `services/repos`; `ImportRepoTickets` (as `ImportTickets`), `RecordImportRefusal` and
  `LastImportError` are reconcile's own methods.

## Owned tables

`tickets`, `intents`, `runs`, `sessions`, `events`, `pushes`, `conflict_paths`, `launches`,
`launch_members`, `run_requests` and `meta`. The SQL lives in
`internal/services/reconcile/store`.

`Raise` and `RequestChanges` no longer touch `review_comments`. The web handlers call
`review.ClearTicket` after the intent is queued, so the clear is a second transaction: the core
store may not write the review service's table. A failed clear leaves the comments showing and the
handler returns the error; a retry queues the intent again. Deleting a ticket row clears its
comments through the `ON DELETE CASCADE` in migration 0051.

## Verify

```sh
go test ./internal/services/reconcile/... && just lint
```
