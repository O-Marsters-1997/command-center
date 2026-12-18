# AGENTS.md

The control plane and orchestration layer for software factories. Command Centre dispatches a DAG
of tickets in order, one worktree per ticket, and delivers each as a pull request a human merges. A
factory, a list of steps written as YAML, decides how each ticket is implemented. Command Centre has
opinions about dispatch and none about implementation
([ADR 1](docs/adr/0001-command-centre-dispatches-factories-implement.md)). Judge whether new work
belongs here against ADR 1's "What Command Centre is not".

Glossary: `CONTEXT.md`. Mechanism: `docs/designs/command-centre-design.md`. Decisions:
`docs/adr/`. Check them before a structural decision; routine work does not need them. An
`accepted` ADR describes what the code should already do, and a `planned` one is decided but not
built. A mismatch with an accepted ADR is a bug to fix, and a mismatch with a planned one is
expected.

## Approach

- **Load the `go-idiomatic` skill before editing any `.go` file**, tests included. Existing code
  that breaks it is not licence to match it.
- **Load the `solid-app` skill before editing anything under `apps/web/src/` or `packages/ui/src/`.** The `require-solid-skill`
  hook refuses Edit and Write there until it has loaded.
- Comments follow `~/.claude/rules/comments.md`.
- **Write source files with Edit or Write, never Bash heredocs, `sed -i` or `perl -pi`.** The
  `require-go-skills`, `require-solid-skill` and `check-written-comments` hooks only see Edit and
  Write.
- Use **bun** in the root workspace (`apps/web`, `packages/ui`, `packages/wire`), never npm, pnpm or yarn.
- Open pull requests as drafts. The repo is squash-merge only, so GitHub's PR state is the only
  honest merge test.

## Layout

One binary. `cmd/ccx` is the entrypoint: it embeds `cmd/ccx/dist` and sees only the exported API of
`apps/server`. `apps/server` is the Go backend, wired together in its root package. `apps/web` is the
Solid app, and `packages/ui` and `packages/wire` are the shared TS
([ADR 21](docs/adr/0021-services-around-a-reconcile-core.md)). Paths below are under
`apps/server/internal/` unless they say otherwise.

- `services/<ctx>`: a service owns its tables, queries, pure `derive/`, routes and page
  builders; its interface is its root package. The rest of `internal/` is the kernel, the adapters
  and the `loop` and `web` shells.
- `services/reconcile/derive`: pure decisions. **Only `derive` derives**
  ([ADR 10](docs/adr/0010-only-derive-derives.md)); it imports only `spend`, `verdict` and `kernel`.
  `kernel/workflow` (steps, plans, efforts) and `kernel/delivery` (PR and push policy) are the
  vocabulary reconcile shares with factory, settings, web and client. `adapter/harness/claude/agentlog` parses agent transcripts.
  `services/insights/derive` is a leaf deriving the insights page from merged-ticket facts; `services/insights/store` reads those facts.
- `loop`: the tick loop. **The loop is the only writer of reconciled state**
  ([ADR 8](docs/adr/0008-the-loop-owns-reconciled-state.md)); verbs queue intents for it.
- `db`: the embedded migrations, `Migrate`, and the `cctest` test database.
- `services/reconcile/store`: Postgres for the reconciled state, and the only importer of
  its generated `sqlc`
  ([ADR 21](docs/adr/0021-services-around-a-reconcile-core.md)). Queries live in
  `services/reconcile/store/queries`, migrations in `db/migrations`. Never edit an
  applied migration. Every migration from 0020 starts transactional files with `SET lock_timeout = '5s';`
  (a `NO TRANSACTION` file holds one statement) and ends with a real Down or the irreversible
  marker `SELECT 'irreversible: <why>'::int;` inside `-- +goose StatementBegin`/`StatementEnd`.
  Migrations 0033 to 0038 have no Down section; they are applied, so leave them as they are.
- `kernel`: the shared vocabulary, the ID types in its root, `kernel/delivery`, `kernel/option`,
  `kernel/repo` and `kernel/workflow`. It imports nothing else in `internal/`.
- `web`: the JSON view-model endpoints under `/api`, `/stream` and the shell for every other GET. It derives nothing:
  views read the Frame the loop published.
- `adapter`: the edges to the outside world, `command`, `gh`, `git`, `harness` (Claude Code behind
  one interface), `meter` (machine and process memory), `notify`, `tracker` and `runner`, with each test double
  beside its adapter (`gh/ghtest`, `git/gittest` and so on).
- `config` sits beside the root package, which composes the tiers, and `apps/server/demo` runs it
  on fixtures.

## Frontend

The stack is unusual and the wrong assumption is expensive.

- **The visual target is `DESIGN.md` (Paper)**, and the component index is `COMPONENTS.md`. Read
  both before UI work. `PRODUCT.md` is the product record `/impeccable` reads. `/design-sync`
  brings the app and the prototype back in line on request; `parity` is optional and gates nothing
  ([ADR 23](docs/adr/0023-app-and-prototype-share-token-and-component-names.md)).
- **One Solid 2 app** in `apps/web/src` renders every page. Go answers each page path with the shell and
  serves JSON. No React, no app framework.
- **`apps/web/src` is routes over one api seam**
  ([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)): `api/` (the only place that calls
  `fetch` or opens an `EventSource`), `routes/<route>/`, `components/layout/`, `primitives/`
  (reactive), `lib/` (pure) and `test/`. Tests sit beside the code: `*.test.ts` under bun,
  `*.test.tsx` under Vitest.
- **View models are the wire.** `apps/server/internal/web/view` structs are the JSON, and `just wire` generates
  `packages/wire/src/*.ts` from them, checked in CI as sqlc output is
  ([ADR 21](docs/adr/0021-services-around-a-reconcile-core.md)). Never hand-edit it. Times travel as
  RFC3339 stamps.
- **Data comes through `useView(path)`** and the pushed `/stream`
  ([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)). The rail sits outside
  the router's outlet and never remounts. Full-viewport overlays such as Settings sit above the rail
  and never unmount it.
- **No derivation in TS** ([ADR 10](docs/adr/0010-only-derive-derives.md)). The client maps a glyph
  word to `glyph glyph-{word}` and renders the labels and keys `view` supplies. TS code that
  recomputes a `derive` value is a bug.
- **Shared components live in `packages/ui/src`** (`@cc/ui`), each with a CSF 3 `*.stories.tsx` file shown in
  Storybook (`just storybook`, which writes `packages/ui/.storybook-url`) and tested by
  `just storybook-test` in Chromium with axe. `design/manifest.toml` maps each design prototype screen
  or component to a story or route.
- Never hand-edit `packages/ui/src/theme.css` (`just tokens`) or `COMPONENTS.md` (`just components`).
- **Per-worktree dev loop.** `just web-dev` starts `ccx demo` and Vite on free ports and prints the Vite URL.
  `just route-check /route` drives it with `@playwright/test`, a second approved
  `apps/web` package; run `bunx playwright install chromium` once.
- **Tailwind v4, CSS-first.** `packages/ui/tokens.css` holds the oklch tokens, and `just tokens`
  emits the `@theme`. The theme is light only: no dark block, no toggle
  ([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)). There is no `tailwind.config.*` and will not be one.
- **Go never depends on Node.** `test`, `e2e` and `lint` are Go-only; the tests that read the built
  assets skip when they are absent. Everything in `dist` is generated and gitignored
  ([ADR 21](docs/adr/0021-services-around-a-reconcile-core.md)).
- **Dev loop:** `just web-dev` starts `ccx demo` and Vite behind a proxy and prints the Vite URL.

**Package allowlist for the bun workspace:** Solid and its tooling, `@kobalte/core` (the only headless
primitive library), `tailwind-variants`, Storybook 10 (`storybook`, `storybook-solidjs-vite`,
`@storybook/addon-vitest`, `@storybook/addon-a11y`, `@storybook/addon-docs` and
`@vitest/browser-playwright`), `@tanstack/charts` (the only chart package), `@playwright/test`,
`@tailwindcss/vite` and `@types/bun`. Add no other component library, CLI scaffolding or package. Dialogs, popovers
and menus use Kobalte
([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)).

- Utilities go in the component, for layout and spacing.
- The state grammar stays named classes, because `view` supplies the words: the `glyph` family
  (`glyph glyph-{word}`), `ribbon`, `meter`, `meter-fill`, `segbar-segment`, `banner`, `flag`,
  `flag-warning`, `avatar`, the `line-*` family, and the `[data-glyph]` mapping
  ([ADR 22](docs/adr/0022-the-ui-is-one-solid-app-over-a-pushed-stream.md)).
- Colour is an oklch token in `@theme` with no dark counterpart, never a literal in a component.

### Working in Solid

Read the installed guidance, never copies: `node_modules/solid-js/CHEATSHEET.md`,
`node_modules/solid-js/skills/solid-2.0/SKILL.md` (before the first edit),
`node_modules/solid-js/skills/reactivity-diagnostics/SKILL.md` and
`node_modules/@solidjs/diagnostics/skills/agent-loops/SKILL.md`.

House rules:

- A bracketed diagnostic code (`[STRICT_READ_UNTRACKED]` and so on) is a defect. Fix it through its
  repair-guide anchor; never silence it with `untrack()` or a lint disable.
- Name every signal, memo and effect with the `{ name }` option, so attribution reports read well.

Definition of done for a frontend change:

- `tsc` is clean.
- `oxlint` with `eslint-plugin-solid` `v2-strict` is clean.
- Vitest with the diagnostics matchers is green.
- The changed route loads through Playwright on `just web-dev` with no bracketed diagnostic code in
  the console, and the `/__solid/diagnostics` costs for the touched component have been read.
- Every shared component it touches has a story, and `just storybook-test` passes.

Solid's official rules block, from https://docs.solidjs.com/guides/ai-tools.md:

#### Solid 2.0

This project uses Solid 2.0 (`solid-js` 2.x with `@solidjs/web`). Components run once;
there is no re-render. Read `node_modules/solid-js/CHEATSHEET.md` before writing Solid code,
especially its last section, "What changed from 1.x".

Rules that matter most:

- Props are read, never destructured: `props.name` inside JSX, a memo, or an effect.
  `function Comp({ name })` loses reactivity. Pass values, not accessors: `<Child count={count()} />`.
- `createEffect(compute, apply)` takes two functions. The first reads reactive values and
  returns a result; the second receives it and performs side effects. One argument is an error.
- Stores are written through the draft: `setStore(s => { s.user.name = "Ada" })`.
  There are no path setters and no `produce`.
- Read reactive values inside JSX, a memo, or an effect, never at the top of a component body.
- Do not write a signal or store from a memo, an effect's compute function, or a component body.
  Write from event handlers, `onSettled`, or actions.

Names that no longer exist, and what to use:

- `solid-js/web` -> `@solidjs/web`; `solid-js/store` -> `solid-js`
- `Suspense` -> `Loading`; `SuspenseList` -> `Reveal`; `ErrorBoundary` -> `Errored`
- `mergeProps` -> `merge`; `splitProps` -> `omit`; `unwrap` -> `snapshot`; `onMount` -> `onSettled`
- `createResource` -> an async `createMemo` or `createStore(fn)` read under `<Loading>`
- `createSelector` -> `createProjection`; `createComputed` -> `createMemo` or a two-function `createEffect`
- `batch` -> writes batch on a microtask (`flush()` applies them now); `on()` -> the compute half of `createEffect`
- `startTransition` / `useTransition` -> built in; `isPending()` reports an in-flight change
- `Index` -> `<For keyed={false}>`; `indexArray` -> `mapArray`; `createMutable` -> `createStore` with draft setters
- `onError` / `catchError` -> `<Errored>` or the `error` option of `createEffect`
- `classList` -> `class={{ active: isActive() }}`; `use:` directives -> `ref={factory(args)}`
- `Context.Provider` -> `<Context value={...}>`; `equalFn` -> `isEqual`; `getListener` -> `getObserver`

Tooling:

- Skills: `node_modules/solid-js/skills/solid-2.0/SKILL.md` (primer),
  `node_modules/solid-js/skills/reactivity-diagnostics/SKILL.md` (every warning code and its fix),
  `node_modules/@solidjs/diagnostics/skills/agent-loops/SKILL.md` (capture evidence, assert budgets),
  `node_modules/@solidjs/web/skills/server-components/SKILL.md` (server components and slots).
- A console warning with a bracketed code, such as `[REACTIVE_WRITE_IN_OWNED_SCOPE]`, is a defect.
  Look it up in the repair guide; do not suppress it.
- Verify a reactive change with `captureArtifact` and `expectNoDiagnostics` from `@solidjs/diagnostics`,
  or `POST /__solid/diagnostics` on the dev server with `{"method":"begin"}` ... `{"method":"end"}`.
- Lint with `eslint-plugin-solid/configs/v2` (or `v2-strict`).
- Docs: https://docs.solidjs.com/llms.txt; append `.md` to any page URL for its Markdown.

## Tests

- Before writing or reviewing a test, load the testing-policy skill.
- `go-idiomatic`'s Testing section is the authority on how a Go test is written.
- Pure logic in `apps/web/src/*.ts` runs under `bun test`. Components run under Vitest with the
  `@solidjs/diagnostics/vitest` matchers. Browser journeys live in `e2e/browser/`, a Bun package of
  Playwright page objects and specs run against `ccx demo --seed 3`; run them with
  `just test-e2e-browser`. A behaviour is tested once, at the cheapest layer that can fail for it.
- `apps/server/internal/db/cctest` reuses one `cc-cctest-v1` container across test binaries and worktrees, with
  a database per test cloned from a migration-hashed template. It sweeps disconnected test databases
  older than five minutes and its container stops after five idle minutes. Set `CC_TEST_DATABASE_URL`
  to use an existing Postgres server instead of Docker; run `just test-db-down` to remove the
  container explicitly.
- `e2e/` drives the real `ccx` binary against a fake `gh` and `tp`, under the `e2e` build tag.

## Boundaries: never hand-edit

- `apps/server/internal/services/*/store/sqlc/**` → `just sqlc`, committed with the query or migration change
- `packages/wire/src/**` → `just wire`, committed with the `apps/server/internal/web/view` change
- `cmd/ccx/dist/**` → `just assets` (builds `apps/web/dist`, copies it), gitignored; a binary built without it is unstyled
  and has no app, so `just build` and `just run` depend on `assets`
  ([ADR 21](docs/adr/0021-services-around-a-reconcile-core.md))
- `apps/web/src/api/preview/fixtures.json` → `just preview-capture`, never committed from a ticket PR.
  Each capture of the live demo rewrites the whole file, so parallel tickets conflict on it. A ticket
  may recapture locally to check its route, then `git restore` it before committing. It is
  recaptured once on the feature branch after the wave merges.
- `go.mod` and `go.sum` are deny-listed for agent pushes (`.command-centre.toml`). Work that
  needs a Go dependency imports it, then stops and names the `go get` for a human to run on the
  branch. `.github/**` is protected, not denied: an agent may change CI, and the PR is labelled
  `cc-protected` and lists the path ([ADR 14](docs/adr/0014-protected-paths-push-and-are-shown-loudly.md)).
