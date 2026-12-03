# Insights service

Serves the insights page, its charts and a ticket's cost chart from facts about merged tickets.

## Interface

- `Module`, built with `New(pool, scoper, clock, logger)` or `Build(Deps)`. `Ticket` and
  `TicketChart` answer for one ticket.
- `Routes(mux)` registers `GET /api/insights`, `GET /insights/chart`, `GET /insights/rework` and
  `GET /s/{owner}/{name}/{n}/insights/chart`.
- `Scoper` is the one thing a shell supplies: it resolves repo and feature into a `Scope` (tabs,
  stages, spend fit, limits). The service never reads shell state itself.

## Owned tables

None. The service only SELECT-joins core tables: `runs`, `events`, `pushes`, `conflict_paths`,
`tickets`, `spans` and `merges`. Their writers stay in `internal/store`.

## Invariants

- `derive/` is pure: it imports only the standard library, `plan/spend` and `kernel/option`
  (`insight-pure` in `.golangci.yml`).
- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`services-store-private`, `insights-sqlc-in-store`).
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`). Shells import it.
- Outside this directory only the shells, `web/view` and `tygo` import `derive`. `internal/store`
  does not (`kernel-no-services`).
- All derivation lives in `derive/`; `module.go` and `service.go` shape and serve.

## Verify

```sh
go test ./internal/services/insights/... && just lint
```
