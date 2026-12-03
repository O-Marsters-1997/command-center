# 29. The UI is one Solid app over view models and a pushed stream

**Date:** 2026-11-30 · **Status:** accepted

## Context

The operator surface is open all day across every tracked project. A ticket's state change, a
verb's outcome and an agent's reply must appear when the loop records them. The loop already runs a
tick as soon as a verb nudges it, so any wait after that is the page's own polling.

Much of the surface is a tool rather than a document: the rail, the diff viewer with its review
comments, the keyboard model, launch and the feature graph. These hold client state (scroll,
expansion, selection, a draft in progress) that has to survive every update.

Components need one source and one catalogue for UI consistency to hold. A component rendered by
both Go templates and a client framework is written twice and drifts. A catalogue can only show the
renderer it runs.

Solid 2.0 reached stable on 2026-11-16
([announcement](https://www.solidjs.com/blog/solid-2-0-the-long-hold/)). SolidStart is retired:
the core and framework-agnostic Vite plugins provide what a metaframework did, including `"use
server"` functions. The async model is built in: a memo may return a promise, `isPending` reads
pending state, and `<Loading>` and `<Errored>` are the boundaries. `createResource`, `batch`,
`startTransition`, `on`, `produce`, `createComputed` and `createMutable` are gone.

## Decision

- **One client app.** Every page is a component in a single Solid 2 app in `apps/web`, written with
  `solid-js` 2.x and `@solidjs/web` as the JSX import source. Vite builds it as a client-only bundle,
  and `cmd/cc` embeds it for the server to serve. There is no SSR, no start mode, no `"use server"` and no Node or Bun
  process at runtime. Go remains the only server.
- **Go serves data, not markup.** Each page reads a JSON view model built by `apps/server/internal/web/view`
  and generated into `packages/wire`, the client's typed contract. The server answers `/api/*` and
  `/stream`. Verbs stay POSTs that queue intents for the loop
  ([ADR 9](0009-the-loop-owns-reconciled-state.md)).
- **Only plan derives, on the wire too** ([ADR 13](0013-only-plan-derives.md)). The client formats
  what it receives and never computes a state, reason, gate or offer. It maps a glyph word to the
  `glyph glyph-{word}` classes, it does not choose the word
  ([ADR 14](0014-glyph-is-the-only-colour-key.md)).
- **The server pushes.** After each tick that changes reconciled state, the loop publishes to one
  server-sent event stream, and the client patches its store from it. No page polls. The run log
  stays its own stream.
- **URLs are unchanged.** Every current path, including `/s/{owner}/{name}/{n}`, `/f/{feature}` and
  `/launch`, is a client route. the server answers every other GET with the app shell, so every view stays
  linkable and the rail stays mounted across navigation.
- **One component library.** Every UI element is a Solid component. Shared components live in
  `packages/ui`, feature code in `apps/web/src`, and every shared component has an entry in a
  component catalogue. It follows the Solid 2
  rules in `frontend-best-practices`:
  - Props are read at the point of use, never destructured.
  - Branches and lists use `<Show>`, `<Switch>` and `<For>`.
  - Async data is an async memo inside `<Errored>` and `<Loading>`, with loading, error, empty and
    success modelled explicitly.
  - Derived values are functions or memos. A split `createEffect` only pushes state out of the
    reactive system.
  - Store writes go through draft setters.
  - `eslint-plugin-solid`'s `v2` config gates every change.
- **Styling is unchanged.** It is one global stylesheet with the `@theme` oklch tokens, light only
  ([ADR 1](0001-one-global-stylesheet.md)), with the fonts embedded and no third-party origin. The
  state grammar stays as named classes.

## Consequences

Ticket state reaches the screen one tick after the loop records it. Client state lives in memory,
so it needs no cookies and nothing re-applies it after an update. A component exists once and is
reviewed in the catalogue.

Go's `html/template` pages, htmx, the `hx-*` conventions, `solid-element` and the swap glue go.
ADRs 1, 14, 15 and 16 are rewritten in place as the migration lands. So are AGENTS.md's frontend
and test sections and the `solid-islands` and `htmx-go-templates` skills. Go tests assert the JSON
view models. Component behaviour is tested in TypeScript, and e2e needs a browser. Pages no longer
render without JavaScript.

ADR 13 now relies on review and lint rather than on the client having nothing to compute with. A
`plan` value that TypeScript recomputes is a bug.

Solid 2 is weeks old. The router, testing library and catalogue tooling may lag behind it, and
1.x-trained habits and docs remain the main source of wrong code.
