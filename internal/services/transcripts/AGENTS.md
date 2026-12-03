# Transcripts service

Streams a ticket's latest run log as server-sent events and builds the log lines the session page
and the stream share.

## Interface

- `Module`, built with `New(rec, logger)` or `Build(Deps)`. `ServeLog` answers the event-stream
  form of `GET /ticket/{ticket}/log`; the web shell calls it because the same path serves the app
  shell otherwise.
- `BuildLogDetail(LogSource, LogFilter)` builds a session's log detail (`LogDetail`) from a log
  file and the ticket's records; `StoredWorked` and `FormatShort` supply the worked line.
- `ReadRaw(path, RawFilter)` reads the raw tab (`RawLog`).
- `LogLine`, `LineOf`, `SayLine`, `Pending` and the `LogFilter` vocabulary are what the page and
  the stream share.

## Owned tables

None. The service reads log files on disk under the run's `LogPath`, and reads
`reconcile.LatestRunLog` and `reconcile.EachTicketEvent` for the path and the records.

## Invariants

- `plan/agentlog` stays shared until phase 7 (usage, reconcile, store and loop all parse
  transcripts); this service imports it and does not own it.
- The service reaches the core only through `reconcile`, never `internal/plan` or `internal/store`
  (`core-via-facade`), and never imports a shell (`services-no-shells`).
- Callers import the service root (`transcripts-via-root`).

## Verify

```sh
go test ./internal/services/transcripts/... && just lint
```
