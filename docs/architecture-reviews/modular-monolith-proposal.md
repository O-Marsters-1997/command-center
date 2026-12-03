# Command Centre as a modular monolith

_Proposal, 2026-12-02, at `dd1a7f45`. The reference is job-scraper's
[ADR 0011](../../../../job-hunting/job-scraper/docs/adr/0011-modular-monolith-by-context.md). This
document uses the `codebase-design` vocabulary: module, interface, depth, seam, adapter, leverage,
locality._

> **Superseded layout.** The diagnosis below stands. The target layout, the rules and the
> sequencing are replaced by `docs/plans/modular-monolith-migration.md`: job-scraper-style
> `internal/services/`, the loop as a shell, and depguard instead of nested `internal/`.

## The short version

Command Centre is split into **horizontal tiers**: `plan` (all derivation), `loop` (all side
effects), `store` (all persistence), `web/view` (all presentation) and `web/src` (all UI). Each
tier is fairly clean inside. But a feature is spread across all of them, so most changes touch
four or five packages, and every tier's interface keeps growing.

The proposal is to keep one binary, one Go module and one database, and to reorganise the Go code
into **vertical contexts**. Each context owns its tables, queries, pure rules and view builders.
The reconcile core (state machine plus tick) becomes one context with a small interface instead of
the kernel that every other package imports. After that, each area can be simplified on its own.

## What the code says today

| Measure | Value | What it means |
|---|---|---|
| PRs since 2026-09-01 touching 3+ of `plan`/`loop`/`store`/`web`/`adapter` | **49 of 86 (57%)**; 12 touch all five | Poor locality. A typical feature is a cross-tier change. |
| Exported declarations in `internal/plan` | ~203 | `plan` is meant to be pure and deep, but its interface is about as wide as its implementation |
| Distinct `plan.X` names used by `loop`, `store` and `web/view` | 208 | Any change to `plan` affects every tier |
| Methods on the concrete `*store.Store` | 104 | One god object. `loop` takes it concretely and uses 37 of them |
| `internal/web/view` | 7,050 lines, 236 exports, reads log files, imports `store`, `gh` and `git` | A second derivation tier with I/O, alongside `plan` |
| Packages imported by `internal/demo` | 13 | A second composition root next to `internal/app` |
| Adapters importing `plan` | `git`, `runner`, `tracker` | Edge adapters depend on domain types, so `plan` changes reach the edges too |
| `store` importing `adapter/tracker` | yes | Persistence depends on an adapter, which is the wrong direction |
| Churn since 2026-10-01 (files) | web 1610, loop 707, store 564, plan 457 | The presentation tier changes most and is the least modular |
| `web/src` | ~60 flat files, 13.4k lines | No feature folders; `pages/insights.tsx` alone is 26 KB |

**Measured again (2026-12-03).** Window: 32 PRs merged into `main` or `feat/modular-monolith` after
#1411 merged (2026-12-02T15:25:18Z). Excluded: #1411 itself, and any PR whose files are all
generated (`internal/store/ccdb`, `*/sqlc/`, `web/src/wire`) or Markdown; none of the latter applied.
Using the baseline's five tiers (`internal/plan`, `loop`, `store`, `web`, `adapter`): 7 of 32 (22%)
touch 3 or more, and 0 touch all five. Counting each `internal/services/<ctx>` as a tier as well:
12 of 32 (38%) touch 3 or more, and 5 touch five or more. `gh` lists at most 100 files per PR, so
very large PRs may undercount. Rerun with `scripts/pr-share.sh [since-timestamp]` (needs `gh` and `jq`).

What already works and should stay:

- **The two-phase tick** (observe, absorb, derive, act) in `loop.RunOnce`, and ADR 9's single writer.
- **Purity enforcement.** depguard `*-pure` rules already fence `plan`, `agentlog`, `verdict`,
  `insight` and `memory`. That is the start of module-boundary enforcement and it carries forward.
- **Adapters with contract tests and doubles beside them** (`gh/ghtest`, `git/gittest`). These are
  real seams with two adapters each.
- **Generated SQL and wire types**, and the per-test-database `cctest` setup.

## Diagnosis

1. **The seams are in the wrong direction.** Today they separate *kinds of code* (pure, effectful,
   SQL, JSON). To work on one subject you have to touch every tier. The job-scraper change
   moves the seams so they separate *subjects* (insights, repos, the reconcile core), and each
   subject keeps its own pure, effectful and SQL parts inside.
2. **`plan` is two modules in one package.** One is the ticket state machine (`Status`, `Derive`,
   `Snapshot`, transitions, gates and intents), which really is deep. The other is a shared
   vocabulary of facts, glyphs, verbs, compose prompts, protected paths, repo settings and
   insights settings that everything imports. That vocabulary is what makes `plan` shallow and
   gives it a large blast radius.
3. **The loop's dependencies are not visible in its interface.** `loop.New` takes `*store.Store`
   concretely and fills seven `With*` options with defaults (`git.Library{}`, `ValidateRepo`,
   `config.Workflows()`). A caller cannot tell from the interface what the tick touches.
   job-scraper's rule is "dependencies are required constructor args, no `With*` setters".
4. **`web/view` derives.** ADR 13 says only `plan` derives. In practice 7k lines of `view` merge
   records into phases, compute failure indices, read prompts from disk and so on. That logic is
   reasonable, but it has no home of its own.

## Target shape

One Go module, one binary, one Postgres. The proposed paths:

```
cmd/cc/                      entrypoint only
internal/
  app/                       the only composition root (demo composes through it)
  reconcile/                 CONTEXT: the ticket state machine and the tick
    machine/                 pure: State, Status, Derive, Snapshot, gates, intents (today's plan core)
    tick/                    the loop: observe → absorb → derive → act (today's loop)
    internal/store/          tickets, intents, runs, sessions, events, pushes, launches, conflicts
    view.go                  board, rail, factory view builders
  delivery/                  push, refresh, retarget, removal, protected paths, verdicts
  workflow/                  workflows, steps, compose prompts, verify (today plan/compose, workflow.go, config/workflows)
  repos/                     repos, projects, import, tracker resolution, repo settings, validation
  insights/                  read model: insight derivation, fact queries, insights view (pilot)
  usage/                     spend fit, meter, utilization_* tables, board spend
  memory/                    sampler + memory_* tables + memory view
  transcripts/               agentlog parsing, session log view, log stream
  review/                    review_comments (ADR 27)
  kernel/                    the small shared vocabulary: TicketURL, SHA, BranchRef, option, GlyphWord
  adapter/{gh,git,runner,tracker,meter,command,notify}   speak their own types, never import a context
  web/                       HTTP shell: routes, /stream, assets. No view logic
  stream/
web/src/
  ui/                        shared primitives (unchanged)
  <context>/                 one folder per context, mirroring internal/<context>
```

`delivery` and `workflow` start inside `reconcile` as subpackages. They become separate contexts
only once their interface with the state machine is small and stable. Separating them before then
would turn every snapshot read into a port.

### Rules (written into an ADR)

- **A context owns its tables.** Only its `internal/store` writes them, and other contexts may
  SELECT-join them. Each context has its own `sql:` block in `sqlc.yaml` that generates into its
  own `internal/store/db`. Migrations stay in one global goose directory, because there is one
  schema and one ordering.
- **A context's interface is its root package**: `New(deps)` with required args, plus a narrow
  facade that the other contexts, `tick` and `web` call. The root also exposes view builders that
  return `internal/web/view`-style wire structs, which `just wire` generates from.
- **Store privacy is enforced by the compiler.** Put each store at `internal/<ctx>/internal/store`.
  Then a cross-context store import fails `go build`, which is the shortest feedback loop an agent
  gets. job-scraper rejected the doubled `internal` because it was hard to read and used depguard
  instead. Here the agent loop is the main consumer, and a compile error arrives before any linter
  runs.
- **The kernel never imports a context. Adapters never import a context or the kernel's domain
  types**; contexts translate adapter types at their edge. This removes `plan` from `git`,
  `runner` and `tracker`.
- **Only the reconcile core derives ticket state.** This is ADR 13 rewritten in place, not
  dropped. Other contexts derive their own facts in their own pure subpackage, as `insight` and
  `memory` already do.
- **The tick is still the only writer of reconciled state.** ADR 9 is unchanged. Contexts that
  write during a tick (memory sampling, utilization) are called through ports that `tick` holds.

## Candidates, in order

Each one is a separate PR that changes no behaviour. The first is a pilot that proves the shape
before the rest commit to it, the same way job-scraper used `applications` as its pilot.

### 1. Pilot: extract `insights`

- **Files:** `plan/insight`, `store/insights.go`, `queries/insights.sql`,
  `web/view/insights.go` (752 lines), `web/src/pages/insights.tsx`. `plan/spend`, `meter` and the
  `utilization_*` tables are a separate `usage` context, because the core reads spend too.
- **Why first:** it is already a pure leaf (`insight-pure`), it owns no tables (only SELECT-joins
  over core tables), it is read-only toward the core, and it is the largest single view file.
  Doing it proves per-context sqlc and the `internal/<ctx>/internal/store` layout. `tygo.yaml`
  already generates one TS file per Go package. Detail: `docs/plans/insights-pilot.md`.
- **Deletion test:** delete `insights` and its complexity stays in one place rather than spreading,
  so it is a real module.

### 2. `memory`, `transcripts` and `review`

These are the same move with the same template. `transcripts` takes `plan/agentlog`,
`view/logview.go`, `view/logline.go`, `view/session.go` and `web/logstream.go`. That is about 2k
lines of log reading that currently live in "the view tier", and they become one module with an
interface like `Session(ref) (SessionView, error)`.

### 3. `repos`

Repos, projects, import, `repocheck`, settings, validation and tracker resolution. This also
removes `store → adapter/tracker`: `repos` translates tracker types at its edge.

### 4. Make the tick's interface honest

- Replace `Deps{Store *store.Store}` and the seven `With*` options with required args, each a
  small interface declared in `tick`, one per context it calls (`ledger`, `forge`, `worktrees`,
  `sampler` and so on).
- Keep the real-Postgres tests. The store is a local substitutable dependency, so testing through
  `cctest` remains correct. Narrowing the interface is for readers, not for introducing fakes.
- Give `RunOnce`'s ~20 sequential phases a named table of steps. Then the tick's ordering
  constraints read as data and a phase can be tested on its own.

### 5. Shrink the core's interface

- Move vocabulary that is only presentation (glyph words, rail groups, stages, tone) into the
  core's view builder. ADR 14 keeps the glyph *word* in the core, but not its presentation helpers.
- Move compose and workflow into `reconcile/workflow`, and protected paths and verdict into
  `reconcile/delivery`.
- Target: the core's facade is `Derive(Input) Snapshot`, plus roughly 15 `Snapshot` queries and
  the `State` enum. The aim is a small interface over the same implementation.

### 6. One composition root

`demo` composes through `app.New(Adapters{...})` with simulated adapters. That takes it from 13
imports to roughly 3 (app, its sim adapters, scenario).

### 7. `web/src` by context

Move files into `web/src/<context>/`, keep `ui/` shared, and add oxlint
`no-restricted-imports` so that one context folder never imports another. Contexts share only
through `ui/`, `wire/`, `view.ts` and `stream.ts`. oxlint is already installed, so no package is
added.

## Monorepo and CI tooling

The setup should be language-agnostic and stay cheap while there is one deployable.

### Boundaries (in order of preference)

1. **Go's `internal/` rule.** The compiler enforces it with no configuration. Use it for every
   store and private subpackage.
2. **depguard strict allow-lists, one rule per context.** This extends the existing `*-pure`
   rules: `files: internal/<ctx>/**`, `list-mode: strict`, allow `$gostd`, its own context, the
   kernel and named facades. It needs no new tool. It also serves as the architecture map, so an
   agent can read in one file which modules may import which.
3. **`go-arch-lint`, only if the depguard file stops being readable.** It is one YAML component
   graph, deny-by-default, and runs with `go run …@version` the way goose already does, so `go.mod`
   is untouched.
4. **TS:** oxlint `no-restricted-imports` per context folder. dependency-cruiser would add a
   package, and the allowlist forbids that.

Rejected: **multiple Go modules (`go.work`).** It would give compiler-enforced seams, but `go.mod`
and `go.sum` are on the deny-list for agent pushes. Several modules would turn every dependency
change into human work, and nested `internal/` gives the same enforcement for free.

### Task runner

| Tool | Fit here |
|---|---|
| **just + path filters** (today) | Enough while there is one binary and one web app. Add `just test-ctx <ctx>` and `just check-ctx <ctx>` so an agent can verify one module quickly |
| **moon** (recommended next step) | Language-agnostic and a single binary. Projects declare `type` (app, library), `tags` and dependencies in `moon.yml`. It enforces layer and tag relationships between projects, runs only affected tasks (`moon ci`), and caches locally and remotely. It handles Go and bun without a JS-centric core |
| Nx | Strongest affected-graph tooling, but it is JS-first. Go support comes from a community plugin, and boundary rules for non-JS projects are behind its paid tier |
| Turborepo | JS-only task graph, so Go would be shimmed through `package.json` |
| Bazel / Pants | Hermetic builds with fine-grained caching. That is far too heavy for one maintainer and one binary |

My recommendation is to adopt moon when a second deployable or a second language app arrives (for
example a separate worker or an iOS client). At that point moon projects would be `apps/cc`,
`apps/web` and `apps/e2e`, with the Go contexts staying as packages inside `apps/cc`'s module.
Until then, moon would duplicate what the Go import graph and `just` already express.

### CI (`.github/**` is deny-listed, so a human makes these changes)

- **Affected-only jobs.** Path-filter `web/**` from Go. Later, `moon ci` replaces the filters.
- **An `arch` job** that runs only depguard's boundary rules. It is fast, fails first, and has a
  name that says what broke.
- **Generated-code drift checks.** AGENTS.md says `just wire` and sqlc output are "checked in CI",
  but `ci.yml` has no `sqlc generate` or `tygo generate` diff step. Add
  `just sqlc && just wire && git diff --exit-code` (or point me at where this check runs, if it
  is somewhere else).
- **A per-context test matrix** once contexts exist: `go test ./internal/<ctx>/...` as separate
  jobs, which gives faster red signals and clearer ownership.

### Agentic work

- **Nested `AGENTS.md` per context**, holding the interface, the tables it owns, its invariants
  and which `just` recipe verifies it. Claude Code loads a subdirectory's `CLAUDE.md` when it reads
  files there, so an agent working in `internal/insights/` sees only that context's rules.
- **One context per ticket** as the default slicing rule for `/to-tickets` and `/fleet`. A ticket
  that spans contexts names the facade change explicitly. This is what turns the 57% figure into
  smaller, lower-risk PRs.
- **A boundary map that an agent can read**: the depguard rules (or `.go-arch-lint.yml`) plus a
  generated `docs/CODEMAPS/contexts.md`, so an agent can see allowed dependencies without
  crawling the code.

## Sequencing and decisions for you

1. **Write the ADR**, "modular monolith by context around a reconcile core", and rewrite ADR 13
   and ADR 4 in place (per-context sqlc).
2. **Ratchet first.** Add depguard rules that describe the *current* allowed graph, so nothing
   gets worse while the extraction runs.
3. Candidates 1 to 7 in order, one PR each. Measure the multi-tier PR share again after 3.

Decisions that are yours to make:

- **Nested `internal/store` (compiler-enforced) or depguard only (job-scraper's choice).** I
  recommend the nested form for this repo.
- **Context names**, especially whether `reconcile` should be called `floor`, `factory` or
  something from `CONTEXT.md`.
- **Whether `delivery` and `workflow` stay inside `reconcile`** (my recommendation for now) or
  become separate contexts later.
- **When to adopt moon.** Decided: right after the insights pilot (phase 2 of
  `docs/plans/modular-monolith-migration.md`).
