# Review service

Owns a ticket's pending review comments: the anchored notes a reviewer leaves on a diff before
requesting changes.

## Interface

- `Module`, built with `New(pool, logger)` or `Build(Deps)`.
- `Add(ctx, ticket, comment, at)` stores a comment and returns its id. An empty body is refused by
  the table's CHECK.
- `Edit(ctx, ticket, id, body)` and `Delete(ctx, ticket, id)` refuse a comment that belongs to
  another ticket with `ErrNotFound`.
- `Comments(ctx, ticket)` lists a ticket's pending comments in creation order.
- `Comment` is `reconcile.ReviewComment`, the shape the follow-up payload carries.
- No caller outside `app` uses the module yet.

## Owned tables

`review_comments`. Reconcile's `Raise` and `RequestChanges` still delete a ticket's comments inside
the transaction that queues the intent, so a raise and its comment clear stay atomic. That
write-join moves in phase 7 and is listed in `services/reconcile/AGENTS.md`.

The comment routes stay in `web` until phase 7: they resolve session refs and diff anchors through
`web/view`. There is no `web/src/review/` folder; the comment UI is part of the changes page, which
stays with reconcile. The core copies of the queries stay until the ticket that moves their callers
deletes them.

## Invariants

- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`review-store-private`, `review-sqlc-in-store`).
- Callers import the service root, never a subpackage (`review-via-root`).
- The service reaches the core only through `reconcile`, never `internal/plan` or `internal/store`.
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`).

## Verify

```sh
go test ./internal/services/review/... && just lint
```
