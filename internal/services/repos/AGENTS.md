# Repos service

Owns the tracked repos and the projects that group them: their phase, refusal and settings read,
and the project rules (name pattern, hue range, membership).

## Interface

| Method                                  | Caller    |
| --------------------------------------- | --------- |
| `Repos(ctx)`                            | any       |
| `Projects(ctx)`                         | any       |
| `UpsertRepo(ctx, repo)`                 | loop only |
| `SetRepoState(ctx, repo)`               | loop only |
| `CreateProject(ctx, project)`           | any       |
| `EditProject(ctx, name, newName, hue)`  | any       |
| `DeleteProject(ctx, name)`              | any       |
| `SetRepoProject(ctx, repo, project)`    | any       |
| `FeatureTickets(ctx, feature, onlyRepo, settings)` | loop |
| `ImportOffers(ctx, settings, tickets)`  | any       |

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
- `plan/repo` holds the vocabulary (`Phase`, `RefusalKind`, `Refusal`, `FullName`); `plan` aliases
  it. `NextRepoStatus` stays in `plan` because it reads `Observation`.

`repos` holds the tracker resolver (`Deps.Resolve`). `FeatureTickets` and `ImportOffers` read
ready repos' trackers and write nothing; the loop passes `FeatureTickets`' result to
`reconcile.ImportTickets`, which owns the ticket write.

The core `internal/store` copies of these methods stay until #1482 deletes them.

## Owned tables

`repos` and `projects`. Read-join: `internal/store/planinput.go:repoStatuses` reads `repos` for
`plan.Input` until phase 7.

## Invariants

- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`repos-store-private`, `repos-sqlc-in-store`). `derive/` imports only `plan/repo` and
  `apperr` (`repos-derive-pure`).
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`). Callers import the service root (`repos-via-root`).

## Verify

```sh
go test ./internal/services/repos/... && just lint
```
