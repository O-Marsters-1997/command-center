# Repos service

Owns the tracked repos and the projects that group them: their phase, refusal and settings read,
and the project rules (name pattern, hue range, membership).

## Interface

| Method                                  | Caller    |
| --------------------------------------- | --------- |
| `Repos(ctx)`                            | loop, web, `cc open` |
| `Projects(ctx)`                         | web       |
| `UpsertRepo(ctx, repo)`                 | loop; `cc demo` seeding |
| `SetRepoState(ctx, repo)`               | loop only |
| `CreateProject(ctx, project)`           | `Routes`  |
| `EditProject(ctx, name, newName, hue)`  | `Routes`  |
| `DeleteProject(ctx, name)`              | `Routes`  |
| `SetRepoProject(ctx, repo, project)`    | `Routes`  |
| `FeatureTickets(ctx, feature, onlyRepo, settings)` | loop |
| `ImportOffers(ctx, settings, tickets)`  | web       |

Package functions: `Validate(ctx, dataDir, repo, now)` checks merge settings, ensures the checkout
and reads the settings file, returning the repo settled Ready or Refused. It shells out to `gh`
and `git`, so the loop calls it on the tick. `ReadSettings` and `Refuse` are its helpers.

- `Module`, built with `New(pool, resolve, clock, publisher, logger)` or `Build(Deps)`. `Routes`
  mounts `POST /projects`, `POST /projects/{name}`, `POST /projects/{name}/delete` and
  `POST /repos/{owner}/{name}/project`. Each publishes `stream.Projects`, then answers 303 to the
  `return` form value under `/repos`, else `/repos`.
- `UpsertRepo` and `SetRepoState` are reconciled state: the loop is the only writer
  ([ADR 9](../../../docs/adr/0009-the-loop-owns-reconciled-state.md)).
- Project writes validate in `derive` and map unique violations to `ErrProjectExists`; a missing
  repo or project is `ErrNotFound`.
- `kernel/repo` holds the vocabulary (`Phase`, `RefusalKind`, `Refusal`, `FullName`); `reconcile/derive`
  aliases it. `NextRepoStatus` stays in `reconcile/derive` because it reads `Observation`.

`repos` holds the tracker resolver (`Deps.Resolve`). `FeatureTickets` and `ImportOffers` read
ready repos' trackers and write nothing; the loop passes `FeatureTickets`' result to
`reconcile.ImportTickets`, which owns the ticket write.

`cc open` (`cmd/cc/open.go`) and `cc demo` seeding (`internal/demo/sim.go`) build their own
`Module` on the pool they open; no code outside this service touches `repos` or `projects` except
the read-join below.

## Owned tables

`repos` and `projects`. Read-join: `reconcile/store/planinput.go:repoStatuses` reads `repos` for
`derive.Input`.

## Invariants

- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`repos-store-private`, `repos-sqlc-in-store`). `derive/` imports only `kernel/repo` and
  `apperr` (`repos-derive-pure`).
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`). Callers import the service root (`repos-via-root`).

## Verify

```sh
go test ./internal/services/repos/... && just lint
```
