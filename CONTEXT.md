# Command Centre

The control plane and orchestration layer for software factories: it dispatches a DAG of tickets in
order, one worktree per ticket, and delivers each as a reviewable pull request. This glossary covers
the language of the app and its operator surface. It is a glossary only. Decisions live in
`docs/adr/`, mechanism in `docs/designs/command-centre-design.md` and product framing in
`PRODUCT.md`.

## Language

### Dispatch and factories

**Factory**:
The SDLC for one ticket: a list of steps plus declarative rules, written as YAML, applied into the
**registry** and interpreted by one generic `Next`. It owns how a ticket is implemented, checked and reviewed, and
never pushes or calls the forge (ADR 1, ADR 2).
_Avoid_: Pipeline, workflow, agent

**Step**:
One unit of a factory: a command step or an agent step with its harness, model, tools and prompt.
Each time it runs it is one **run**.
_Avoid_: Stage, phase, task

**Step choice**:
The model and effort the owner picked at launch for a step that left them blank.
_Avoid_: Override

**Verdict**:
The named result a step ends with. An agent reports it; a command's is `passed` or `failed`, from
its exit code. CI's result is a separate thing and stays in the `verdict` package.
_Avoid_: Outcome (that is how a run ended)

**Route**:
Where one verdict of one step leads: another step, Done or Park.

**Judging step**:
A step whose verdict is about the work itself, such as check or review.

**Format**:
The rule set a revision runs under. `ccx/v1` is pass or fail; `ccx/v2` is routes.

**Event**:
Something from outside that a factory answers: `conflicts`, `redCI`, `reviewComments` or `messages`.
It runs a step of its own or carries on in one of the factory's steps.
_Avoid_: Input (what the event carries), trigger

**Factory outcome**:
What `Next(history, input?)` returns for a ticket: `Run(step)`, `Done(title, body)` or
`Park(reason)`. Derive calls `Next` each tick; no current step is stored.
_Avoid_: Result, decision

**Fix round**:
A judging step's verdict leading to a step that can commit.

**Cause**:
Why a step ran. A repeat run carries the judging verdict that opened its fix round.

**Repeat run**:
A run whose cause is a fix round, a stale verdict or an input.

**Registry**:
Command Centre's store of factory and planner bundles in Postgres: the YAML plus the prompts it
references. An apply whose content hash changed adds a numbered revision, and each name points at its
latest of each kind. Users keep the source wherever they like and apply it with `ccx apply` (ADR 2).
_Avoid_: Repository (that is a git repo), library, catalogue

**Planner**:
A list of agent steps that turns a spec into a ticket DAG, which a human approves before anything
launches. It is chosen when a plan starts, apart from any factory (ADR 3).
_Avoid_: Breakdown, decomposer

**Plan**:
A planner's output for one feature: tickets with their repos, bodies and `blocked_by` edges, stored
with its spec and the planner revision that ran. Nothing reaches the tracker until the
owner approves it (ADR 3).
_Avoid_: Breakdown, draft tickets

**Spec**:
The document a planner starts from, such as a PRD.
_Avoid_: Brief, ticket (a ticket is what a planner produces)

**Workflow**:
The `ccx/v1` document holding a factory and an optional planner. The code and API still call any
registry entry a workflow.
_Avoid_: Pipeline

**Binding**:
The link from a repo, project or feature to a factory. A launch resolves it per ticket, feature
then project then repo then the default, and stores the factory and revision it picked.
_Avoid_: Scope (that is a view filter), assignment

**Harness**:
The agent runtime an agent step runs through. Claude Code is the only one, behind one interface
(ADR 4).
_Avoid_: Runner (the adapter that spawns processes), model, agent

**Lifecycle**:
The states dispatch moves a ticket through: Blocked, Ready, **Building** (the factory is working),
**Built** (the factory returned `Done`), **Awaiting raise** (a manual repo waits for the owner),
**In review** (the PR is open) and Settled, with **Parked** when the factory returns `Park`.
Dispatch owns every arrow; the factory owns what happens inside Building (ADR 1). Each finer
**state** refines exactly one lifecycle state.
_Avoid_: Status, workflow state

**Stage time**:
How long a ticket spent in one lifecycle stage (Blocked, Building, In review and so on), between its
launch and its merge.

**Between steps**:
Time in Building when no step was running, including time spent failed.

### The work

**Ticket**:
One unit of work the app is driving, identified by its URL. Rendered as one row.
_Avoid_: Task, row (that is how a ticket renders), issue

**Ref**:
The tracker's own identifier for a ticket, as the board renders it (`#CC-1`), and the link back to
the tracker. A ticket has exactly one ref.
_Avoid_: Ticket (a ref names the work, it is not the work), number, key, ID

**Handle**:
The `owner/repo#n` shorthand a client may type in place of a ticket's URL. The Daemon resolves it
against tracked tickets and refuses one that matches none or several; output always carries the URL.
_Avoid_: Ref (the tracker's own identifier), ID, slug

**Feature**:
The tracker's own grouping of tickets. It is the unit the board scopes to, the unit a launch is
offered against, and the only grouping with routes of its own, `/f/{feature}` and its graph. A
ticket belongs to at most one feature; a ticket the tracker puts in two is a tracker problem the app refuses rather than
resolves. Its tracker label prefix is `project:`, an outside string the app reads and does not rename.
A feature is closed under `blocked_by`: every blocker of every ticket it holds is
itself in the feature, unless that blocker has already merged. An import that would break
closure is refused whole, the same way a two-feature ticket is.
_Avoid_: Group, epic, milestone, slice

**Slice**:
The set of tickets a single authorisation covers.
_Avoid_: Batch, group, selection, feature

**Exhausted**:
A property of a slice: every ticket it covers has produced a pull request, so the loop has nothing
further to start from it. It says the agents are finished, not that you are — an exhausted slice is
typically still waiting on your review.
_Avoid_: Done, complete, finished (each reads as merged), drained

**Run**:
One process spawned for one step of a ticket's factory.
_Avoid_: Job, execution, attempt

**Peer**:
Another ticket with an open branch based on `main`, which this one is tested against for conflict.
Peership is not a plan fact and implies no blocker. It covers every open main-based ticket,
whatever slice or feature authorised it.
_Avoid_: Sibling (implies shared blockers, which peership does not require), neighbour, rival

**Settled**:
A ticket the loop has withdrawn: its worktree is gone, its issue is closed and it no longer takes
part in reconciling. Its outcome is merged or closed without merging. Live views hide it by default
([ADR 16](docs/adr/0016-a-merged-ticket-settles.md)).
_Avoid_: Archived, removed, deleted

**Done**:
The surface's word for settled tickets: the Tickets tab, the rail group and the "See all done" links.
Its glyph is `done`, including for a ticket closed without merging.
_Avoid_: Finished, completed, closed (closed is one outcome)

**Settle**:
The verb the loop queues on its own for merged, closed and withdrawn work and the operator can still press
([ADR 16](docs/adr/0016-a-merged-ticket-settles.md)). It withdraws the ticket and writes its
settled snapshot. `derive.VerbRemoveWorktree` keeps its name.
_Avoid_: Remove worktree (the worktree is a detail), archive, close

**Settled snapshot**:
The frozen row in `settled_tickets` that the loop writes in `Withdraw`'s transaction: the ticket's
outcome and the facts the ledger and the settled page show. Re-importing the ticket deletes it.
_Avoid_: Archive, history row, tombstone

### State

**State**:
The one label derived for a ticket each tick, from `derive.Status`.
_Avoid_: Status (reserved for `derive.Status`, the function that derives it), phase

**Reason**:
The sentence `derive.Status` returns beside a state, naming the blocker where there is one.
_Avoid_: Why, message, description

**Verb**:
A mutating action a state offers, queued as an intent and applied by the loop on a later tick.
_Avoid_: Action, command, operation

**Intent**:
A queued verb that the loop has not yet consumed.

**Raise**:
The verb that consents to a ticket's reviewed commit becoming a pull request. It binds to the commit
you reviewed, so any later commit voids it. In a repo that gates on it, a finished ticket waits in
`awaiting PR` until you give it.
_Avoid_: Approve (GitHub's word for a review on an open PR), publish, ship

**Tick**:
One pass of the reconcile loop, in phases: prune, intake, observe and absorb, operator verbs, then
automatic steps. Each phase reads one load of the store made at its start, and the two act phases
each read one Frame.

**Rules**:
Everything configured that a decision reads: stacking per repo, check predicates, mergify SHA,
compat check, deny lists, `max_agents`, `spend_limit_5h`. Built by
`derive.RulesFor` from Config and the owner's `owner_settings` row into a `derive.Rules`; those two
are the only sources.
_Avoid_: Policy (reserved for `delivery.Policy`, push refusal), settings

**Protected path**:
A path the push policy lets through but records on the push and flags loudly on the board, session
page and PR; a **denied** path refuses the push instead.
_Avoid_: held, gated, restricted

**Snapshot**:
What `reconcile/derive` derives for every ticket in one pass from the Observation and the Rules: its state,
reason, verbs and base, plus the tick's launch, push and draft decisions. Never stored.
_Avoid_: Observation (the raw facts a tick read, which a Snapshot is derived from), view model

**Frame**:
One load of the store and the Snapshot derived from it, built only by `reconcile.Frame` and only by
the loop, so the board and the loop derive under the same Rules.
_Avoid_: Snapshot (only the derived half), state, context

**Published Frame**:
The latest Frame the loop built, held in memory with a sequence number. The loop publishes one after
absorb, after the operator verbs and at the end of the tick; pages, the rail and the verb check read
it, and none derives of its own. Before the first publish there is none and the board answers
"cc is starting".
_Avoid_: Cache, board state

**Absorb**:
The phase after observe: fold into the store everything that already happened. Repo states,
checking waits, launch intents, cancels, kills, take-over and hand-back, follow-up interrupts,
disposed runs (with their spend readings), verdict transitions, merge and first-CI events, and the
observation itself. It reads the load made at observe's start and derives nothing. Absorb spawns
and pushes nothing, so the Frame built after it sees every fact the tick can learn.
_Avoid_: Reconcile (the whole tick), ingest

**Act**:
The last two phases of a tick. Operator verbs run against one Frame. Then the live parts of the
observation (local tips, worktrees, process liveness) are re-read, and the automatic steps
(overdue kills, push, the draft gate and launch) run against a second Frame.
_Avoid_: Apply, execute

### The surface

**Attention**:
Why a ticket needs Olly: asked, stuck, review, with you, housekeeping, or none. Derived per ticket
beside its state. It is distinct from the board's attention sections, which group tickets for display.
_Avoid_: Priority, urgency

**Taken**:
A ticket Olly has taken over in a terminal. Its Attention is `with_you` whatever its state; the loop
does not launch it, run auto steps on it or apply any verb but `hand-back`. It is distinct from a held
intent, the 5-second undo hold.
_Avoid_: Locked, claimed

**Inbox**:
The published Frame cut down to tickets with an Attention, ordered asked, stuck, review, with you,
housekeeping. Served at `/api/inbox`, long-polled by `ccx`.

**ccx**:
The one Command Centre binary. `ccx serve` is the Daemon; every other subcommand is a client of the
running Daemon and never opens the store.
_Avoid_: cc (that is the C compiler on PATH)

**Daemon**:
The one running `ccx serve`: the loop, the store and the HTTP surface every client talks to. There
is one per machine, kept alive by launchd.
_Avoid_: Server (the HTTP part of it), backend, instance

**Board**:
The table of tickets sectioned by attention: Needs you, In progress, Ready, Blocked, Done. It
renders on `/tickets`, `/f/{feature}` and a repo page.
_Avoid_: Table, list, grid, dashboard

**Scope**:
The narrowing applied to the board, by feature, by repo or by project, reached through `/f/{feature}`,
`/repos/{owner}/{name}` and `?project=`. It decides which tickets render, never what the loop reconciles: every
ticket is still observed, derived and acted on whatever the scope. A blocker chain is admitted
whole when any of its tickets is in scope, so a blocker outside the scope stays visible.
_Avoid_: Filter (that is the attention tabs on `/tickets`), view, selection, narrowing

**Repo**:
One tracked repository, named `owner/name` from its remote and cloned by the app. A ticket belongs to exactly
one repo, matched from its URL. The second scope axis, and the one a working directory can imply.
A GitHub repository the app does not track is not a repo here; it is a search result until you
track it.
_Avoid_: Codebase, checkout (that is
where a repo's working copy sits), configured repo (repos are no longer configured)

**Project**:
A named set of repos. A repo belongs to at most one project. The third scope
axis. Made only by grouping repos from a repo's page and never inferred. Not the tracker's `project:`
label prefix, which marks a feature (ADR 7).
_Avoid_: Workspace, folder, feature (that is the tracker's grouping of tickets)

**Track**:
To make a GitHub repository a repo: the app records it, clones it and starts reconciling its
tickets. Offered from the empty state a search lands on when the chosen repository is not yet a
repo. Its opposite is untrack.
_Avoid_: Add, register, connect, configure

**Detail**:
The page for one ticket's latest run at `/s/{owner}/{name}/{n}`: its header, the prompt the run was
given, the transcript, the stack panel and the verbs. It replaces the panel that used to expand
under a board row.
_Avoid_: Drawer, expansion, panel

**Launch modal**:
The dialog that opens at `/f/{feature}/launch` from a feature, or at `/launch` on a feature picker,
with no board selection, listing the tickets one launch would cover as Ready now and On unlock. Its toggles change nothing: only confirming
writes. Unticking a ticket others depend on is refused, naming them, so the set it confirms is
always closed under blockers. It also takes the launch's context and a **step choice** for each agent
step: the context is appended to every composed prompt, so it is part of the prompt hash the launch
authorises, and each step choice is what that step's runs spawn with (a launch stored before step
choices keeps its one model and effort, and one with neither spawns on the configured model).
_Avoid_: Dialog, popup, drawer, preview (that is the label a ticket carries inside it)

**Grammar**:
A reusable markup-and-style pattern with exactly one definition, a named class or a shared
component. The glyph, the board table, the segbar and the run-log line are each a grammar.
_Avoid_: Component (that is any Solid function), widget, partial (that is how a grammar is stored)

**Pair**:
One app route and one prototype page, compared at 1440px and 390px and listed in
`design/manifest.toml` with its selector map. Parity is optional and gates nothing (ADR 23).
_Avoid_: Screen, mapping

**Element**:
One node of a pair that the selector map names on both sides by the same `data-component` or
`data-part`. Its computed styles are what `parity` compares.
_Avoid_: Component (that is any Solid function), selector

**Parity**:
The state in which every element of a pair matches within tolerance, or differs by a recorded known
difference. `parity check --pair <name>` proves it.
_Avoid_: Sync, diff

**Fixture**:
A per-pair command printing JSON that maps an exact `/api` path to a response body, so both sides of
a pair render the same data. Any `/api` call it does not cover fails the check.
_Avoid_: Mock, seed (that is `cc demo --seed`)

**Known difference**:
A manifest entry naming one element, property and both values, with a reason, for what the
prototype cannot show. If either value changes the mismatch returns.
_Avoid_: Exception, ignore

**Token**:
A custom property in `tokens.css`, the one file on each side where a design value is written. The
app's copy is `packages/ui/tokens.css`, and `theme.css` is generated from it (ADR 23).
_Avoid_: Variable, theme value, literal (that is a value written outside the token file)

**Run phase**:
A span of a run's log, cut at each skill invocation. Always qualified — bare "phase" means a
product phase.
_Avoid_: Section, stage, step

**Spend**:
What a run or ticket cost, as a percentage of the weekly subscription window, with its `cost_usd`
on a second line. The five-hour window is the pause gauge, not a spend figure. A ticket's spend sums
its runs until its PR merges. Until the factor fit is calibrated, the percentage is an estimate from
the owner's plan setting and says so (ADR 19).
_Avoid_: Usage, price. "Cost" is admitted only as the `cost_usd` figure, the API-equivalent weight in dollars shown beside a percentage, never as the headline.

**Utilization reading**:
One `rate_limit_event`'s account-wide utilization of a window, stored with its time.
_Avoid_: Quota, limit (the limit is what utilization is a fraction of)

**Glyph**:
The status mark drawn beside a ticket, one of eight words derived from its state by `State.Glyph`:
blocked, ready, running, pending, checking, attention, done, failed. The surface colours by glyph,
never by state, and the rail's group is a function of it (ADR 22).
_Avoid_: Pill, tone, badge, icon, status

**Sidebar**:
The left column of every page: the app's destinations, All tickets, Insights and Repos, over the
rail. It sits outside the router's outlet, so navigating never loses the rail's scroll or focus.
_Avoid_: Nav, menu, drawer

**Rail**:
The sidebar's session list: Needs you, Running, Queued and Done. It never remounts,
keeps its scroll and expanded features in client state, updates from the pushed stream and takes
the selected session from the current URL (ADR 22). Below 760px it is the home screen.
_Avoid_: Collapsed nav, mini sidebar, icon bar, session list

**Last visit**:
The time of the operator's previous visit to Home, kept as the `meta` key `last_visit`. Home recaps
what settled since then. It is UI state, written by the web, not reconciled state.
_Avoid_: Last seen, session start

**Empty state**:
What a page shows when it has nothing live, one of three kinds chosen by the server: **first run**
(nothing has ever been imported), **caught up** (everything has settled) and **filtered** (the active
filters match nothing, with a chip per filter and a way to clear them). Each offers the fastest next
step, usually a launch.
_Avoid_: Blank slate, zero state, no results

**Breadcrumb**:
The top bar's path to the current page: project, feature and title on a session, project and
feature on a feature, `Repos` and the repo on a repo, one crumb elsewhere. Sits beside the sidebar, outside the router's outlet.
_Avoid_: Header, nav

## Relationships

- A **feature** contains zero or more **tickets**; a **ticket** belongs to at most one **feature**
- A **slice** authorises one or more **tickets**; a **ticket** may appear in many slices over time
- A **slice** is **exhausted** once every **ticket** it covers has a pull request
- A **ticket** has exactly one **state** per **tick**, and a **state** offers zero or more **verbs**
- A **verb** becomes an **intent**, which a later **tick** consumes
- A **state** has exactly one **glyph**; a **glyph** covers one or more **states**
- A **grammar** has one definition and many use sites
- A **workflow** holds at most one **planner** and exactly one **factory**; a **binding** names one **workflow**
- A **factory** holds one or more **steps**; each time a **step** runs it is one **run**
- A launch fixes each **ticket**'s **factory**; only a re-run resolves it again
- A **ticket** has zero or more **peers**; peership crosses **slice** and **feature** alike
- A **ticket** has exactly one **ref**
- A **project** contains zero or more **repos**; a **repo** belongs to at most one **project**
- A **ticket** belongs to exactly one **repo**; a **feature** spans one or more **repos**
- A **feature** contains every unmerged blocker of every **ticket** it contains
- A **scope** admits a blocker chain whole when any of its **tickets** matches
- A **launch modal** confirms exactly one **slice**, drawn from one **feature**
- A **ticket** has zero or more **runs**; only the latest one renders
- A **run** produces a log of **run phases**, and one **spend** figure
- The **board** contains **tickets** sectioned by attention; a **detail** belongs to exactly one **ticket**

## Example dialogue

> **Dev:** "Four rows went red at once. Is that four problems?"
>
> **Operator:** "Look at the **board**. One **ticket** is `failed` and three are `queued` behind it.
> That's one problem — the **reason** on each queued row names the blocker."
>
> **Dev:** "So do I press a **verb** on all four?"
>
> **Operator:** "Only the blocker. The other three are unattended — filled discs. The loop moves
> them the moment the blocker's PR opens. Ring means it's parked until you act, and only the failed
> one has a ring."
>
> **Dev:** "And the ring on the `merged` row at the bottom?"
>
> **Operator:** "Same rule. Merged looks finished but the loop will never clear it — you have to
> remove the worktree. It's yours."

## Flagged ambiguities

- **"worktree"** was used for two things: the prototype's third column header, which holds the
  ticket title, and `row.Worktree`, which is a filesystem path. Resolved: **worktree** is the path,
  always. The column showing the title is headed **ticket**, and its subordinate line is the
  **reason**.
- **"task"** was the glossary's word for a unit of work while the schema, the Go code and half the
  board called the same thing a **ticket**, leaving `Ticket` meaning the work in Go and the tracker
  reference in the UI. Resolved: **ticket** is the work, at every layer. The board's `#CC-1` column
  is headed **ref**. Task is gone.
- **"phase"** had two senses before this work and now has three: product phases in
  `prd-command-centre.md`, build-step phases in GitHub issues #2–#7, and a span of a run's log.
  Resolved: the log sense is always **run phase**, never bare "phase". The other two collision
  remains, and the operator-surface PRD's rule stands — name a phase, do not number it.
- **"cost"** was used for both the live token count and the settled dollar figure. Resolved: **spend**
  is a percentage of the weekly window, on a run and on a ticket. **Cost** is only the `cost_usd`
  dollar figure, the secondary line beside it.
- **"group"** named three things at once: the board's layout of a blocker and the tickets waiting
  on it, the tracker's own grouping that the import page lists, and an internal key tying one
  authorisation's intents together. Resolved: the board no longer lays out groups (ADR 22), so
  **group** has no entry here. The tracker's grouping is a **feature**. The third is not a domain
  term.
- **"status"** was used for both a ticket's derived label and the Linear project status in the
  prototype. Resolved: **state** is the derived label; the prototype's project status has no
  referent in this app, whose **project** is a set of repos and has no status.
- **"project"** named the tracker's label prefix (`project:<slug>`) for a **feature** and now also
  the app's set of repos. Resolved: **project** is the set of repos (ADR 7). The label prefix stays
  an outside string, and what it marks is a **feature**.
- **"scoped feature"** was used for "every feature the app knows about", while **scope** is
  reserved here for the board's narrowing by feature or repo, which made the phrase circular.
  Resolved: the features list shows every feature the **tracker** offers, imported or not, and
  **scope** keeps its one meaning.
