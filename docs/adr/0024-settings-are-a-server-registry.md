# 24. Settings are a server registry

**Date:** 2026-12-15 · **Status:** accepted

## Context

The owner can only change how Command Centre behaves by editing `config.toml` and restarting. A
Settings page needs somewhere to keep the owner's edits, and a way to show them without the client
learning what each setting means ([ADR 10](0010-only-derive-derives.md)).

## Decision

- **Settings is one page built from a server registry of setting definitions** (`internal/settings`).
  The web client renders what it is sent and derives nothing.
- **The set of setting keys is closed.** Owner edits live in `owner_settings`, a single row with one
  typed, `CHECK`ed, nullable column per editable setting. NULL means no override.
- **`config.toml` is never written.** It is read once at startup, and supplies the default for each
  override plus the read-only values.
- **Each tick, `reconcile.Module` applies the owner row to `derive.Daemon` with `settings.Apply`.**
  `derive.RulesFor` stays the loop's only read path.
- **Each change applies instantly** through `POST /api/settings`, with Undo and reset.
- **v1 is machine scope only.** v2 adds per-repo rules that resolve into `derive.Rules`' per-repo
  maps. Their name is still open: CONTEXT.md reserves **Scope** and lists "settings" as a word to
  avoid for Rules.

## Rejected

- **Writing `config.toml`.** It would race hand edits, drop comments and formatting, and make the
  file both input and output.
- **A string-keyed `Resolve`.** `Resolve("key")` moves the closed key set out of the type system, so
  a typo or a removed key fails at runtime instead of compile time.
- **jsonb or key/value storage.** It cannot `CHECK` a value per setting and lets unknown keys in.
  Typed nullable columns keep both constraints in the schema.

## Consequences

Adding a setting is a registry entry, a column and a `CHECK`, never a client change. Config still
decides the default, so an empty `owner_settings` row behaves exactly as today.
