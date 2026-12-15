# Review service

Owns a ticket's pending review comments: the anchored notes a reviewer leaves on a diff before
requesting changes.

## Interface

- `Module`, built with `New(pool, logger)` or `Build(Deps)`.
- `Add(ctx, ticket, comment, at)` stores a comment and returns its id. An empty body is refused by
  the table's CHECK.
- `Edit(ctx, ticket, id, body)` and `Delete(ctx, ticket, id)` refuse a comment that belongs to
  another ticket with `ErrNotFound`.
- `Comments(ctx, ticket)` lists a ticket's pending comments in creation order, leaving out
  soft-deleted ones.
- `Get(ctx, id)` finds a comment by id alone and reports its ticket and whether it is deleted.
  `SetDeleted(ctx, id, deleted, at)` soft-deletes or restores it, which is what `ccx comments
  delete|restore` use so a restore keeps the id.
- `Comment` is `reconcile.ReviewComment`, the shape the follow-up payload carries.
- No caller outside `app` uses the module yet.

## Owned tables

`review_comments`. `ClearTicket(ctx, ticket)` deletes a ticket's comments; the raise and
request-changes handlers call it after reconcile queues the intent (not atomic with it, see
`services/reconcile/AGENTS.md`).

The comment routes stay in `web`: they resolve session refs and diff anchors through
`web/view`. There is no `web/src/review/` folder; the comment UI is part of the changes page, which
stays with reconcile.

## Invariants

- `store/` is private to this service, and only `store/*.go` imports `store/sqlc`
  (`review-store-private`, `review-sqlc-in-store`).
- Callers import the service root, never a subpackage (`review-via-root`).
- The service reaches the core only through `reconcile`, never `reconcile/derive` or `reconcile/store`.
- The service never imports `internal/loop`, `internal/web`, `internal/app` or `internal/demo`
  (`services-no-shells`).

## Verify

```sh
go test ./internal/services/review/... && just lint
```
