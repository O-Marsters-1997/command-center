# 22. The UI is one Solid app over view models and a pushed stream

**Date:** 2026-11-30 · **Status:** accepted

## Context

The operator surface is open all day across every tracked project, and is reached from a phone over a
tailnet. A ticket's state change, a verb's outcome and an agent's reply must appear when the loop
records them. Much of the surface is a tool: the rail, the diff viewer with review comments, the
keyboard model, launch and the feature graph, all holding client state that must survive every update.
A component rendered by two renderers is written twice and drifts.

## Decision

- **One client app.** Every page is a component in one Solid 2 app in `apps/web`, built by Vite as a
  client-only bundle and embedded in `ccx`. There is no SSR and no Node process at runtime. Go is the
  only server.
- **Go serves data, not markup.** Each page reads a JSON view model from `web/view`, generated into
  `packages/wire` ([ADR 21](0021-services-around-a-reconcile-core.md)). Verbs are POSTs that queue
  intents. The client derives nothing ([ADR 10](0010-only-derive-derives.md)).
- **The server pushes.** `GET /stream` is a server-sent event stream of `{seq, topic}`, carrying no
  state. The client refetches what the topic covers, as a conditional GET. The loop publishes three
  times per tick, once per Frame ([ADR 9](0009-the-tick-runs-in-phases.md)). One SharedWorker owns the
  stream for the browser. No page polls.
- **Pages are client routes beside a rail that never remounts.** Every page is linkable, and the server
  answers every non-API GET with the app shell. A full-viewport overlay such as Settings sits above
  the rail and the page and never unmounts either; its URL stays linkable, and loading it directly
  shows the overlay over home.
- **`apps/web/src` is routes over one api seam.** `api/` is the only place that calls `fetch` or opens
  an `EventSource`, and maps errors once. Each route folder owns its files. `components/layout/` is the
  shell, `primitives/` is reactive and `lib/` is pure.
- **One component library.** Shared components live in `packages/ui` with a story each. Kobalte is the
  only headless primitive library, used for dialogs, popovers and menus.
- **Glyph words are the only colour key.** Derive maps each state to one of eight words: blocked,
  ready, running, pending, checking, attention, done and failed. The client maps the word to
  `glyph glyph-{word}` and `data-glyph`, never chooses it, and never writes a colour. Segbars, meters,
  ribbons and banners colour by glyph too.
- **One stylesheet, light only.** Tailwind v4, CSS-first, built by Vite. Colour is an oklch token with
  no dark counterpart ([ADR 23](0023-app-and-prototype-share-token-and-component-names.md)). Fonts are
  embedded and no page makes a third-party request.

## Consequences

State reaches the screen one refetch after the loop records it. Client state lives in memory, so
nothing re-applies it after an update. Pages do not render without JavaScript. A new state needs one
row in derive's glyph table, and a TypeScript value that recomputes a derived one is a bug.
