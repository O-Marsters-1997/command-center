# 15. Pages are client routes beside a pushed stream

**Date:** 2026-10-09 · **Status:** accepted

## Context

A session rail sits beside every page: Needs you, In flight by feature, Settled. A rail rebuilt on
every click or update would lose its scroll, its expanded features and focus. Every page, including
the launch dialog, should be linkable. State must reach the screen when the loop records it, not
when a poll next fires ([ADR 29](0029-the-ui-is-one-solid-app-over-a-pushed-stream.md)).

## Decision

- Every page is a client route: `/s/{owner}/{name}/{n}`, `/f/{feature}`, `/f/{feature}/graph`,
  `/f/{feature}/launch`, `/launch`, `/tickets`, `/insights`, `/repos`, `/repos/{owner}/{name}`.
  Navigation changes the route and never remounts the rail.
- `GET /stream` is a server-sent event stream. An event is `{seq, topic}` with topic `tick`,
  `projects` or `memory`. It carries no state and no ticket keys: the client invalidates what the
  topic covers and refetches it. A refetch is a conditional GET, so an unchanged view model answers
  `304` against its ETag.
- The loop publishes `tick` three times per `RunOnce`, each a Frame publish
  ([ADR 12](0012-the-two-phase-tick.md)): the Frame built after absorb, the Frame the automatic
  phase reads after the verbs, and the Frame built at the end of the pass. Project handlers publish `projects` and the memory sampler
  publishes `memory`.
- The stream has no `Last-Event-ID` and no replay. A comment-line heartbeat every 15 seconds keeps
  it open. A subscriber that falls behind is closed, and a reconnecting client refetches.
- One SharedWorker owns the stream for the whole browser, because HTTP/1.1 allows six connections
  per origin and a stream per tab would spend them.
- The rail holds its scroll, expanded set and selection in client state, and the selected session
  comes from the current route.

## Consequences

A change reaches the page one refetch after the loop records it. The three tick publishes put the
absorbed state, the operator's verb outcomes and the finished tick on screen as each lands, rather
than all at the end. GitHub-side latency, the `store.TickPeriod`, is unchanged and out of scope.
