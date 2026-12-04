# 33. Browser end-to-end tests live in `e2e/browser`

**Date:** 2026-12-04 · **Status:** accepted

## Context

Playwright is already in the repo as tooling: `apps/web/scripts/` holds `route-check`,
`design-shots` and `prototype-capture`. The only browser tests are five journeys in
`apps/web/journeys/journeys.spec.ts`, started by a `webServer` block in `apps/web/playwright.config.ts`.
Nothing runs them: not moon, not the Justfile, not CI.

They sit in the web package, so they share its `package.json`, its tsconfig and its lifecycle
with code they should only observe. The Go txtar suite in `e2e/` already owns "the real binary,
end to end", so a second suite there belongs beside it.

## Decision

- **Location.** Browser journeys live in `e2e/browser/`, a Bun package with its own
  `package.json`, listed in the root `workspaces`. `apps/web` keeps the scripts, which are tooling
  and assert nothing, and loses `journeys/` and `playwright.config.ts`; the scripts keep
  `@playwright/test` in `apps/web`. It is already on the package allowlist in `AGENTS.md`, so the
  new package adds no dependency.
- **The system under test is `cc demo`.** The package's `webServer` builds the assets
  ([ADR 16](0016-built-assets-are-generated-not-committed.md)), builds `cmd/cc` with `-tags=demo`
  and runs `demo --seed 3 --speed 0.5` on the port in `CC_API_PORT`, default 7790. A fixed seed makes the
  fixture identical on every run. It starts a fresh process and never reuses one.
- **Layout.** Page objects, one per route, own every locator and action; specs hold intent and
  assertions only. Locators are by role and accessible name, never by CSS class or test id unless
  the role has none. Assertions use Playwright's auto-waiting `expect`; no fixed sleeps.
- **What belongs where.**
  - A Vitest component test: one component's rendering and events, with no server.
  - A `bun test` file: pure client logic.
  - A txtar script in `e2e/tests/`: a verb or loop behaviour that needs the binary, git, the
    database and the process runner, and no browser.
  - A browser journey: something only a real page proves. Routing, the pushed `/stream` reaching
    the DOM, keyboard model, focus and layout state that survives an update. A journey asserts what
    `view` supplied and derives nothing ([ADR 13](0013-only-plan-derives.md)).
  A behaviour is tested at the cheapest layer that can fail for it, once.
- **Running locally.** `e2e/browser/moon.yml` defines the project `e2e-browser` with a `test`
  task that depends on `cc:assets`, runs with `cache: false`, and is wrapped by the new recipe
  `just test-e2e-browser`. `just check` runs `e2e-browser:test` beside `e2e:test`. Chromium installs once with `bunx playwright install chromium`.
- **Running in CI.** A job installs Bun, Go and Chromium (`bunx playwright install --with-deps
  chromium`), runs `just test-e2e-browser`, and uploads `e2e/browser/playwright-report` and traces
  as an artifact on failure. The workflow file is `.github/**`, which agents cannot push, so a
  human adds it from this description.

## Consequences

- The journeys run on every pull request for the first time. A flaky journey blocks merge, so the
  rule above on auto-waiting and no sleeps is the cost of that gate.
- `apps/web` no longer depends on a built Go binary for any test; Go still never depends on Node
  ([ADR 16](0016-built-assets-are-generated-not-committed.md)).
- The browser suite is slower than txtar. It stays small: new journeys need a failure only a page
  can show.
