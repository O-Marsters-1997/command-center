# Reconcile service

The facade over the reconciled state the loop owns: tickets, intents, runs and the facts
`reconcile/derive` derives from. It holds the SQL in `reconcile/store` and the pure decisions in
`derive`, `delivery` and `workflow`. `Derive` is a pure function the loop calls against in-memory tick
state; `Load` returns the `derive.Input` it reads.

## Interface (frozen)

`New(st, spender, cfg, workflows)`. `Module` embeds `*store.Store`, so the methods below are the
store's, promoted; the module's own are `Load`, `Frame`, `Absorb` and `EachTicketEvent`. **Caller**
is who may call it: `anyone` or `loop` only
([ADR 8](../../../../../docs/adr/0008-the-loop-owns-reconciled-state.md)).

| Method | Caller |
|---|---|
| `Load(ctx) (derive.Input, error)` | anyone |
| `Queue(ctx, VerbRequest) (int64, error)` | anyone |
| `PendingIntents(ctx, verb) ([]derive.Intent, error)` | anyone |
| `Tickets(ctx) ([]Ticket, error)` | anyone |
| `LatestRunsByTicket(ctx)`, `LastError(ctx)`, `LastObservation(ctx)` | anyone |
| `LastImportError(ctx) (ImportError, bool, error)` | anyone |
| `Consume(ctx, id, Consumption) error` | loop |
| `Absorb(ctx, Absorption) error` | loop |
| `RecordSpawn(ctx, Spawn) error` | loop |
| `RecordDisposition(ctx, Disposition) error` | loop |
| `RecordPush(ctx, Push) error` | loop |
| `RecordRefreshConflict(ctx, RefreshConflict) error` | loop |
| `ApplyLaunches(ctx, now) error` | loop |
| `Withdraw(ctx, ticket, now, Settlement) error` | loop |
| `ClaimExpiredRunLogs(ctx, now) ([]derive.RunID, error)` | loop |
| `AppendEvent(ctx, Event) error` | loop |
| `RecordTickError(ctx, at, msg) error` | loop |
| `PruneHistory(ctx, now) error` | loop |
| `RunBaseline(ctx, derive.RunID) (string, error)` | anyone |
| `PassRuns(ctx)` | anyone |
| `QueueLaunch(ctx, LaunchRequest) error`; the request carries the workflow revision the owner confirmed | anyone |
| `ResolveWorkflow(ctx, factory.Subject) (Workflow, error)`: the binding resolved afresh, for a re-run | loop |
| `QueueEditTicket(ctx, EditRequest) error` | anyone |
| `QueueTrack(ctx, repo, seedPath, at) (bool, error)` | anyone |
| `PendingEditTicketIntents(ctx)`, `EditTicket(ctx, ticket, branch, blockedBy)` | loop |
| `TrackPending(ctx, repo)`, `FeatureFirstLaunch(ctx, feature)` | anyone |
| `RunDetails`, `SessionRunsForTicket`, `IntentHistory`, `Activities`, `SettledTicket(ctx, url) (SettledTicket, error)`, `SettledTickets(ctx, SettledQuery) (SettledPage, error)`, `SettledFeatures(ctx, repos) ([]string, error)`, `LastVisit(ctx) (Option[time.Time], error)`, `BoardTicketSpend` | anyone |
| `MarkVisit(ctx, at) error`, the `meta` key `last_visit`; UI state, not reconciled state | web, via `POST /api/visit` |
| `WithdrawHeld`, `IntentConsumed`, `Events`, `LatestRunLog`, `Raise`, `RequestChanges` | anyone |
| `Effort`, `AgentChoice`, `StepName`, `RedCheck`, `PathMatch`, `DeliveryPolicy`, `RunIDPlaceholder`, `TickPeriod`, `ErrIntentTooLate`, `ParseEffort`, `AllEfforts`, `ClassifyPaths`, `DecodeFollowUpPayload`, `Unreachable` | anyone |
| `ImportTickets(ctx, feature, repo, tickets, now)`, `RecordImportRefusal(ctx, feature, ticketURL, message, now)` | loop |
| `PushedTips(ctx) (map[derive.TicketURL]derive.SHA, error)` | anyone |
| `Workflow`, `Step`, `StepRun`, `StepEvidence`, `AgentChoice`, `Effort`, `ResolveBrief`, `Compose*`, `PathMatch`, `PathPolicy`, `ClassifyPaths`, `DeniedPaths`, `ProtectedPaths`, `ProtectedSection`, `ProtectedLabel`, `RunSession`, `TickPeriod`, the `Event*` kinds, `ErrArmedDependent`, `DecodeFollowUpPayload` | aliases in `loopapi.go`: the loop reaches `workflow`, `delivery` and `store` names through the root |
| `PendingRunsAwaitingDisposition`, `RecordPrompt`, `RecordQuestion`, `InsertSessionRunSkeleton`, `InsertCutFailedRun` | loop |

Types the facade returns (`ImportError`, `ImportedTicket`, `FeatureConflictError`,
`FeatureClosureError`) are real types owned by this service. `New`'s workflow map is what the module
hands to `derive`.

## Decisions

- `New` takes `map[string]derive.Workflow`: `config.Workflows` is a function, not a type.
- `Queue` takes the store's `VerbRequest` and returns the intent id: a `derive.Intent` has no
  queue time or `QueuedBy`. Launch, edit-ticket and track intents have their own `Queue*` methods.
- `New` takes the reconcile `*store.Store`, not a pool: it keeps `statement_timeout` and the
  connection cap, and avoids a second `database/sql` wrapper over the pgx pool.
- `Absorption` carries the observation, verdicts, checking-tick increments and resets, and disarms.
- `PendingIntents(verb)` is the per-verb read; the all-verbs map is the store's
  `PendingIntentsByTicket`, read inside `Load`.
- `Withdraw` takes `now` and the `Settlement` frozen with the withdrawal; run files outlive it by
  `RunLogRetention`, and `ClaimExpiredRunLogs` hands the loop the runs whose files are due.
- Reconcile owns `PruneHistory` and `RecordDisposition`. The first prunes consumed intents and tick
  errors; memory samples are pruned by `memory.Prune`. The second writes a run and its intent
  outcome, both reconcile tables.
- `repos`, `memory` and `review` are their own services; `ImportTickets`, `RecordImportRefusal` and
  `LastImportError` are reconcile's own methods.
- `internal/loop` and `internal/web/view` may import `reconcile/derive`: the loop runs the pure
  decisions against in-memory tick state, and the view models are the wire for what `derive` returns.
  Every other caller goes through this facade.
- The `users` table has no reader and no owner: migration 0019 dropped it with the login feature,
  and no service claims a table that no longer exists.

## Owned tables

`tickets`, `intents`, `runs`, `sessions`, `events`, `pushes`, `conflict_paths`, `launches`,
`launch_members`, `run_requests`, `settled_tickets` and `meta`. The SQL lives in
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
