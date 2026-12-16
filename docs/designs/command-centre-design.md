# Command Centre — design

**Date:** 2026-08-22 · **Status:** describes what is built

This document describes the mechanism the code implements. It makes no claim to override the
code: where the two disagree, read the code and fix whichever is wrong. A launch has no `done`
state (`docs/adr/0011-launches-fill-slots-oldest-first.md`); exhaustion is derived every tick
and never written.

Product framing lives in `PRODUCT.md`, terms in `CONTEXT.md`; this document is the mechanism.
Where it disagrees with an ADR, the ADR is the decision. Of
`docs/adr/0003-a-workflow-is-an-optional-planner-plus-a-factory.md`, the bindings are built and
the planner and plan gate are planned, so they are not described as built here. A launch pins
a workflow revision, and each revision carries the content hash ADR 2 calls the bundle's hash.

A local app that takes a DAG of tickets across several repos and dispatches each to a factory
inside its own worktree, delivering the result as a reviewable pull request. **The user
authorises a slice of work and reviews the resulting PRs; everything between those two acts is
the app's job.** Command Centre has opinions about dispatch and none about implementation: how a
ticket is implemented, checked and reviewed is its factory's business
(`docs/adr/0001-command-centre-dispatches-factories-implement.md`).

The purpose is a *backlog of reviewable pull requests produced without being blocked between
them*. A ticket's dependency is satisfied when its blocker's PR is **open**, not merged, so
throughput is decoupled from review latency. If unlock waited for merge, the app would be a
more elaborate way to run one agent at a time.

It does not decide *what* to build (planning skills do), it does not decide *how* a ticket is
implemented (the factory does) and it does not perform git or GitHub mechanics (`treepad` and
`gh` do). It launches each ticket's factory inside an authorised slice, watches the runs,
delivers what they produced as a pull request, reads CI, and shows one page.

**Non-goals.** It never merges, never rebases, never runs tests, never repairs a stack, and
never decides a ticket is done. CI decides whether work is sound; the user decides done by
merging. **It also never chooses work**: nothing outside an authorised launch is ever
started.

---

## 1 · Division of labour

| Layer | Singularly responsible for | Must never |
|---|---|---|
| Planning (`to-plan` → `to-tickets` today, the planner of ADR 3 later) | Above-ticket knowledge: which repos, which **edges** (`blocked_by[]`) | Execute anything, or express chain semantics |
| **User** | Which work exists, which slice to authorise, review, merge | — |
| **Factory** (a YAML step list in the registry, interpreted by `Next`) | How one ticket is implemented, checked and reviewed: which step runs, whether a step passed, fix rounds, parking, the pull request's title and body | Push, open a PR, call the forge or reread CI (ADR 1) |
| **App** | Dispatch: unlock, launch and pin the factory, liveness, delivery (pushing, PR draft state, CI reading, retargeting a child PR when its parent merges), one status page | Merge, run tests, choose work, hold tracker or domain knowledge, decide how a ticket is implemented |
| Harness (`adapter/harness`, Claude Code behind one interface) | Spawning an agent step, resuming a session, liveness, and yielding the run's transcript, logs and usage | Anything outside that interface parsing Claude's output or naming its flags (ADR 4) |
| treepad (Go library) | Cutting, removing and listing one repo's worktrees | Know that a workspace or a second repo exists |
| Mergify's merge queue | Integrating at merge time — merges `main` into the branch (`update_method: merge`, both repos) and re-runs CI. **Only PRs based on `main` enter it** (`base=main` is the first `common_checks` condition in both files), which is why the app owns the retarget step above |
| CI | Whether the work is sound | — |
| GitHub | Review, merge, deleting a merged branch (`deleteBranchOnMerge: true`, both repos — verified via API) | — |

**treepad is a library dependency, and its surface is three calls** — `treepad.New` (a branch
off a `Base` ref), `treepad.Remove` (always `Force: true`) and `treepad.List` — and never
`tp batch sync`, `gh stack link`, or `restack`. The app does not shell out to `tp`. Stacking
needs a `Base` on the worktree and a `--base` on `gh pr create`; it does not need batch
machinery. **The app learns worktree paths from the worktree list**, never by
reimplementing treepad's path derivation.

The app never imports treepad's `batch/` package. This is **a rule, not a structure** —
`batch/` is exported and importable across repos — and it holds because `unlock` is a
*different* predicate (edges + PRs → base), not a re-implementation of `ready`. If the app
ever needs a treepad predicate verbatim, import it rather than mirroring it.

The app's unlock gate is **OPEN or MERGED**, matching `batch.ReadyToMaterialise`
(`batch/ready.go:20-22`), without calling it. OPEN alone
would strand descendants whose parent merged before they got a slot.

## 2 · Data flow

```
spec.md
  │  to-plan          (one small feature)
  ▼
docs/plans/<feature>.md
  │  to-tickets
  ▼
app task table
  (ticket_url, repo, blocked_by[])
  │
  │  USER selects a slice, reads the preview, authorises
  │  → launch + launch_tickets (prompt hashes), workflow revision pinned
  ▼
  │  app tick, every ~15s:
  ▼
OBSERVE   git fetch origin --prune · PR snapshot (§3) · pid liveness · worktree facts
  │       any read fails → the tick stops here: no transitions, no launches (inv. 10)
  ▼
DECIDE    unlock(edges, PRs) → {unlocked, base_branch, reason}   (pure)
          Next(history, input?) → Run(step) | Done | Park        (pure, per ticket)
          push plan · verdicts · draft state · launch plan        (pure)
  ▼
ACT       treepad.New(Branch, Base: origin/<base_branch>) · harness.Spawn(step)
          on Done: push + gh pr create --base <branch> --label keep-open
          gh pr edit --base main when a parent merged
  │  each step is a fresh-context run: agent or command → handoff → exits
  │  the next tick calls Next again with the new run in history
  ▼
required checks green (stacked base unmoved) → "review me"
stacked base moved                           → "base moved"  (verb: refresh)
only the cross-repo compat check red          → "waiting on producer deploy"
anything else red                             → "needs you"
  │
  │  USER reviews and merges, bottom-up; the app retargets children; Mergify's queue integrates
  ▼
merge → dependents' unlock re-derived
```

## 3 · The tick

One reconcile loop, level-triggered — it never branches on why it woke. **Sleep-after-work,
never overlapping**: the next tick starts ~15s after the previous one finishes. The tick has
three phases; the split is the design's central structural property, because it is what
makes a failed read safe (the tick simply does not act) and what makes every decision a
table test.

### Observe — all I/O that reads the world

1. **`git -C <repo> fetch origin --prune`** per repo. treepad never fetches before cutting
   (`git worktree add` uses the local ref, `lifecycle/lifecycle.go:69`; its only fetch is
   `internal/treepad/restack.go:87`). `--prune` because both repos delete branches on merge,
   and a stale remote-tracking ref would make a deleted base look cuttable.
2. **The PR snapshot**, two calls shaped by `gh pr list`'s real defaults (`--state open
   --limit 30` — which would hide merged PRs entirely and truncate below `support-app`'s
   open-PR count today):
   - one bulk read per repo:
     `gh pr list --state open --limit 100 --json
     number,headRefName,headRefOid,baseRefName,baseRefOid,isDraft,state,statusCheckRollup`
   - one fallback read per **tracked branch** absent from the bulk result:
     `gh pr list --state all --head <branch> --json number,state,baseRefName,headRefOid`
     — this is what detects MERGED and CLOSED. Tracked branches are the app's own task
     branches, so the fan-out is bounded by the working set (~10), not the team's PR volume.

   `internal/adapter/gh` normalises the result before anything else sees it: the rollup is a
   **multiset of a union type** (live data shows one check name appearing five times at one
   head SHA with mixed CANCELLED/SUCCESS, and `StatusContext` entries with no `name`), so it
   is reduced to **latest completed run per name** (by `startedAt`), with `CheckRun` and
   `StatusContext` collapsed into one `CheckState`. That reduction is the package's first
   table test. Nothing outside `internal/adapter/gh` touches gh's JSON shape.
3. **Liveness** per `running` task: `ps -o stat=,etime= -p <pgid>` plus a process-start-time
   identity check; see invariant 6 (§9) for why not `kill(-pgid, 0)`. Alive → running,
   whatever the log says. No timing rule. Read-only here; the consequences are decided in the
   next phase.
4. **Worktree facts**: `git worktree list --porcelain` (the authoritative branch → path
   map), plus per active worktree: dirty?, commits since the run's baseline, unresolved
   merge?

**If `git fetch` or any `gh` read exits non-zero, the tick ends here** (invariant 10):
no state derived from GitHub changes, nothing launches, the failure lands in `events`, and
the page shows tick age and the last error. An empty PR list from a failed call must never
be read as "no PRs" — that mistake would walk every `checking` row to `needs you` and every
open-blocker dependent to `blocked` in one tick.

### Decide — pure, global, over the snapshot

5. **Intents.** Verbs clicked on the page since the last tick (they are queued, not applied
   inline — §8) are folded in as inputs.
6. **Unlock** (§4): `(edges, PR snapshot) → {unlocked, base_branch, reason}` per task. Pure;
   "would this launch, and off what, and why is it waiting?" is a table-driven test. The
   `reason` is what the page renders on `queued` rows.
7. **The factory outcome** of each ticket: derive calls the ticket's factory `Next(history,
   input?)`, where `history` is its step runs with the evidence the app recorded (exit code,
   commits since *that run's* baseline, handoff text, skipped) and `input` is none, an owner
   message, review comments, a red CI log or a conflict (§5a). The result is `Run(step)`,
   `Done(title, body)` or `Park(reason)`. No current step is stored, and `Next` is never called
   while the ticket has a live run. The app records evidence and never interprets it; whether a
   step passed is the factory's call.
8. **The push plan** (§7): every app-owned branch whose local tip differs from its last
   pushed tip, whose diff against its base clears the repo's push policy. This is deliberately
   a *reconciliation*, not an event: it delivers a dead run's commits, a `re-run`'s new
   commits, and a `refresh`'s merge commit through one code path.
9. **Verdicts** (§8) over the normalised snapshot; draft state; merges and closures.
10. **The launch plan**: every task that is unlocked, belongs to an **active launch**, whose
    recomposed prompt hash matches the hash recorded at authorisation (§4b), has no prior
    run, and fits under `max_agents`. **`max_agents` is global, applied after all repos'
    unlock results are in** — inside a per-repo loop it would deterministically starve every
    repo after the first. In-flight tickets whose factory wants another step take slots
    before fresh tickets (`docs/adr/0011-launches-fill-slots-oldest-first.md`).

    This step touches nothing outside an active launch. The tick never adds a task, never
    reads a tracker, never starts a ticket's first run twice; every re-run is a user verb.
    Later steps are not new launches: they are `Run(step)` outcomes of the same pinned factory.

### Act — execute the plan

11. Delivery (`docs/adr/0013-cc-owns-delivery.md`): when a factory returns `Done(title, body)`,
    the app pushes and runs `gh pr create --base <base_branch> --label keep-open` with the
    factory's title and body (the output of the step the factory declares as its pull request
    step; an empty body gets the ticket title and commit list, and a factory with none gets
    the same default). **If an open PR already exists for the branch, it is adopted, never
    duplicated** — that makes a crash between create and record a non-event. `keep-open` because both repos auto-close PRs
    after 14 days of inactivity (`.mergify.yml`, both), which would otherwise close a parked
    row and cascade its dependents.
12. Retargets: for each child whose parent merged, `gh pr edit --base main` (idempotent if
    GitHub's own retarget-on-branch-delete already did it) — §4a.
13. Cuts and spawns per the launch plan and each `Run(step)` outcome: `treepad.New` with
    `Base: origin/<base_branch>`, then the harness spawns the step (an agent step) or the app
    runs it in the worktree (a command step). Intent is recorded before each outward effect (invariant 20), and worktree
    existence is re-read from git, not inferred from run rows — so a crash between cut and
    record is also a non-event.

Goroutines: **the loop and HTTP — two, not five.** Step processes are polled by the tick
(a re-attached process after a crash is not a child, so `Wait` was never available in the
recovery path anyway; one mechanism for both cases). HTTP handlers write only the intent
queue. If tick duration becomes visible, the deferred tune is "at most one PR read in flight
per repo; the loop reads the last snapshot plus its age" (§12) — measured, observe costs ~6s
on one repo, which fits the 15s period with room.

## 4 · Unlock

Unlock is a **pure function of the dependency edges and the PR snapshot**, computed fresh
every tick, returning per task whether it can start, what its base is, and why it is
waiting:

```
unlock(task, prs) → { unlocked, base_branch, reason }

  edges are classed first:
    stacking edge — blocker in the same repo
    gating edge   — blocker in another repo (never affects unlock or the base)

  over stacking edges only:
    none               →  unlocked, base = main
    exactly 1, PR OPEN →  unlocked, base = the blocker's branch   (stacking on)
                          unlocked, base = main                    (stacking off)
    exactly 1, MERGED  →  unlocked, base = main
    2+                 →  unlocked iff EVERY blocker is MERGED, base = main
```

`base_branch` is a **branch name**. The two consumers need different forms and one value
cannot serve both: `treepad.New` takes a ref and gets `origin/<base_branch>` (a bare parent name
may not resolve locally — verified); `gh pr create --base` takes the branch name.

**Open is enough**, and this is the load-bearing decision. A descendant stacks on unlanded
work — that is what stacking means, and it is what keeps the fleet from idling on review
latency. **A draft PR counts as OPEN**: unlock asks only whether there is something to cut
from, and a draft's branch exists. (Whether building on a colleague's WIP is *wise* is the
launch preview's job to surface, not unlock's to forbid.)

**A merged blocker's base is `main`, not its branch.** Both repos set
`deleteBranchOnMerge: true`, so a merged blocker's branch does not exist; its change is in
`main`.

**`stacking` is a per-repo flag** (`.command-centre.toml`, [ADR 5](../adr/0005-repos-are-tracked-and-carry-their-own-settings.md)).
Off, unlock's *timing* is identical — a dependent still launches the moment its blocker's PR
opens — but every base is `main`.

**Fan-out is not a chain.** Four tickets sharing one blocker each get base = that blocker's
branch. There is no chain between them, so nothing serialises them and there is no chain
contract for `to-tickets` to get wrong. `to-tickets` emits `blocked_by[]` and nothing else.

**Fan-in cannot stack** — nothing can be cut from two branches at once — so a task with 2+
blockers takes `main` and waits for all of them to merge.

**Unlock does not start anything.** A task launches only when it is unlocked *and* belongs
to an active launch (§4b). Unlock alone puts a row in `ready`, where it waits for a human.

PR identity throughout is `(repo, headRefName)` — a branch name alone collides the moment a
second repo exists.

### 4a · Stacks are never repaired

When a parent branch advances — a review fix pushed onto it — its descendants do not have
that change. **The comparison exists only for stacked bases** (`base_branch` ≠ the repo's
default branch): the app compares the descendant's recorded base SHA against
`origin/<parent>`'s tip post-fetch, and marks the row `base moved`. A root's base —
`origin/main` — moves 130–187 times a fortnight on these repos (measured); being behind
`main` is *normal*, and integrating it is Mergify's queue's job (`update_method: merge`,
with a `Queue when ready` rule that exists precisely for `#commits-behind>=1`). An
unconditional comparison would make `base moved` the steady state of every root row.

`base moved` has **two causes with two repairs**:

- **The parent advanced.** Verb: `refresh`.
- **The parent merged.** GitHub deletes the branch and retargets the child PR to `main`; the
  app confirms with `gh pr edit --base main` (idempotent), records `base_branch = main`, and
  the row's `refresh` now targets `origin/main`. This is the *normal terminal case* of every
  stacked PR, not an edge — `origin/<parent>` ceasing to exist must not strand the verb that
  names it.

**`refresh` is a contract, not just a command:**

1. Precondition: no live run in the worktree and no unresolved merge (invariant 4).
2. `git fetch origin <branch> && git merge --ff-only origin/<branch>` — reviewers'
   "commit suggestion" clicks and Mergify's own `update_method: merge` push to the app's
   head branches. Not a fast-forward → `needs you`; the app never rewrites history.
3. `git merge origin/<base_branch>`. **Conflict → `refresh conflicted`**: the worktree is
   left mid-merge, the verb is `abort` (`git merge --abort`), and the worktree path is shown as
   copy-paste text. The app composes no resolve prompt and has no resolve verb: resolving is
   the owner's, in that worktree, or the factory's when the conflict reaches it as input
   (§5a). A commit on the branch afterwards still passes `verify_command` before the push
   step sees the tip (item 5).
4. On success the local tip differs from the pushed tip, so **the push step delivers it**
   (§3.8).
5. **A clean merge or restack is not proof the result compiles** (issue #110): two chain-mates
   independently adding the same helper at different points in the same file merge with no
   conflict at all, and only a real build catches the redeclaration. A repo naming
   `verify_command` runs it in the worktree right there, before the push step ever sees the
   new tip; a failure records `verification failed` and refuses the automatic push — `retry-push`
   and `re-run` are the human's way past it, the same two verbs `push failed` offers. A repo
   naming none is unaffected. The failure latches the same way `refresh refused` does: the
   automatic pass never retries a tip it already marked failed, but a later push, or a fresh
   restack that itself verifies clean, supersedes it without needing one.

The repair is a merge, not a rebase: squash is **server-enforced** in both repos
(`allow_merge_commit: false`, `allow_rebase_merge: false` — verified via API, and **asserted
at startup**, `internal/loop/repocheck.go`), so there is no history to preserve, and a
descendant PR's three-dot diff stays clean under repeated refreshes (verified — merge
commits from the parent do not pollute the review).

There is no `rebase --onto`, no patch-equivalence check, no `gh stack link`, and no
`stack-stale` state. Mergify's queue does not rebase (`update_method: merge`), and **it never
sees a stacked PR at all** — `base=main` is the first `common_checks` condition in both
repos, so a child enters the queue only after the retarget above. The genuinely untested
remainder — auto-retarget timing, and the queue's behaviour on a just-retargeted child — is
named in §13.9. One related hazard, named as an invariant: both repos carry a "Merge when
ready" rule with **no base condition**, so labelling a stacked child `ready-to-merge` would
squash-merge it *into its parent branch* with no checks. **The app never applies that label,
and the page warns on any non-`main`-based row that carries it** (invariant 2).

### 4b · A launch is the unit of consent

The user selects a set of tasks and authorises it. That set — a `launches` row plus its
`launch_tickets` — is the **entire scope within which the tick may spawn anything**.

The preview shown before authorising lists what starts now, what starts on unlock and off
what base, and what is refused and why. It is where a wrong base or an unexpected chain
becomes a line the user reads rather than an afternoon of wasted agent work. **It also shows
the base's verdict** where the base is a blocker's branch — "you are about to build on a red
parent" is a line to read, not a rule to enforce.

**Consent is bound to content.** The preview composes each task's prompt to render it;
`hash(composed)` is stored on the `launch_tickets` row at authorisation. At launch time (§3.10)
the tick recomposes and refuses to spawn on mismatch. A launch can sit `queued` for hours;
without the hash, the user's yes would attach to whatever the ticket says *later*.

**The factory is pinned the same way** (`docs/adr/0002-a-factory-is-a-step-list-fixed-at-launch.md`).
At confirm, each ticket's binding resolves feature, then project, then repo, then the default
(`docs/adr/0003-a-workflow-is-an-optional-planner-plus-a-factory.md`) to a workflow, and the
launch records that workflow and its current **revision**. Each run records the revision it
ran under. A later apply adds a revision only when the content hash changes and never edits
an existing one, so a publish or a rebinding affects only later launches. Derive gives a
pass's later steps, follow-ups and resumes the revision of the pass's first run; a re-run
starts a new pass and picks up the current revision. The launch preview shows the factory
each ticket will run beside model and effort. A binding is configuration and is never part
of reconciling (§8).

A launch is `active` until the user cancels it. It is never marked finished: a launch is
**exhausted** once every ticket it covers has a pull request, and the tick derives that fresh
each pass rather than writing it down (`docs/adr/0011-launches-fill-slots-oldest-first.md`). **Cancelling
stops the tick starting anything further from that slice and leaves running agents alone**;
the tick still pushes and reads CI for work already in flight — cancel withdraws consent for
*future* work, it does not orphan finished work. Killing is per-row and separate. A
cancelled member that never launched reads `cancelled` (verbs: `remove worktree` if one was
cut, `launch` to re-authorise).

`launches` and `launch_tickets` record decisions no amount of reading the world can
reconstruct — as does `runs` (§8).

### 4c · One conflicting peer proceeds at a time

When two open main-based branches conflict, only one is ready at a time. The higher-ref one
has its push held (`push_pending`) and its reason names the peer. Nothing here stops a merge conflicting a
peer, which is git rather than policy; what it stops is the peer being offered as ready
before its turn, which is what makes a resolution get thrown away by the next merge. The
hold offers no verb: the loop releases it on a later tick once the lower-ref peer merges or
closes, so nothing deadlocks.

**Observe compares peer tips with the call it already makes.** Every tick, `MergesCleanly`
runs `git merge-tree --write-tree --name-only` per open branch against `origin/main`. The
peer sweep calls it again per pair of open tips, keyed on the pair, so a tick where no one
pushed makes zero peer calls. One push recomputes that branch's n−1 pairs; only a cold
start pays the full C(n,2).

**The sweep runs in ref order and holds only behind a ready peer.** Where A conflicts with
B and B with C but A and C do not, that order holds C behind a B which is itself about to
be held. Sweeping in ref order while carrying the ready set leaves A ready, holds B behind
A, and lets C go, because C's only conflict is no longer ready.

**Everything else is the owner's.** `conflicts_with_main` offers `refresh`; a conflicting
refresh leaves the worktree mid-merge for the owner to resolve there or abort. The app never
launches an agent of its own to resolve one; a conflict reaches a factory only as input to
`Next` (§5a).

## 5 · State machine

Two independent facts decide where a task sits before it runs: is it **unlocked** (§4), and
is it **authorised** (§4b). Neither alone starts anything.

**Status is derived, not stored.** One pure function computes the label from the stored
facts — launch membership, the factory outcome and its latest run's evidence, latest push, verdict, unlock
result, base kind — and the page, the tests, and `events` all call it. That is what keeps
the unlocked × authorised cross a real 2×2, lets `queued` say *why* (waiting on a base is
hours-or-forever; waiting on a slot is seconds — the page must not render them alike), and
gives orthogonal flags somewhere to live: draft-ness is a flag on a row, not a state.

```
              unauthorised        authorised
   blocked  →   blocked      │      queued  (reason: base / slot)
   unlocked →   ready        │      queued
                  │                   │
             user launches      tick launches
                  └─────────┬─────────┘
                            ▼
        running ──► checking ──► review me ──► merged
           │            │
           │            ├──► base moved ──(refresh)──► checking
           │            │         ├──(conflict)──► refresh conflicted
           │            │         └──(verify fails)──► verification failed
           │            ├──► waiting on producer deploy ──► checking
           │            └──► needs you
           ├──► failed
           ├──► push pending ──► checking
           ├──► push failed / push refused
           └──► awaiting input

own or parent PR closed unmerged:  a member that has RUN  ──► withdrawn
                            a member never launched ──► blocked / queued (re-derived)
```

| State | Means | Verbs |
|---|---|---|
| `blocked` | a stacking blocker has no OPEN or MERGED PR, or its base conflicts; unauthorised | launch (authorises; starts on unlock) |
| `queued` | authorised, waiting — the row says for what: its base, or a slot under `max_agents` | cancel |
| `ready` | unlocked, unauthorised — the row a human acts on | **launch** |
| `running` | a step's process is alive | kill, follow-up |
| `awaiting input` | the agent asked a question and stopped | follow-up, re-run |
| `awaiting PR` | the repo's `raise` is `manual`, the agent finished with commits and nothing is pushed; the loop holds the first push (ADR 24); **raise** carries the reviewed SHA and pushes only while the local tip still equals it, else records `raise_refused` | raise, follow-up, re-run |
| `push pending` | the agent finished with commits and the push is held: a blocker is unmerged, or a conflicting lower-ref peer goes first (§4c) | none |
| `checking` | pushed, PR open, CI running or not yet reporting | re-run, follow-up |
| `review me` | PR open, every gating check green (stacked base unmoved) | none |
| `ci failed` | a gating check is red | re-run, follow-up |
| `base moved` | stacked base advanced past the recorded base SHA, or the parent merged (base now `main`) | **refresh**, re-run, follow-up |
| `refresh conflicted` | `refresh`'s merge conflicted; worktree left mid-merge | abort |
| `conflicts with main` | this branch's own merge-tree read against `origin/main` conflicts (ADR 3) | **refresh** |
| `verification failed` | a clean merge or restack's configured `verify_command` failed (issue #110) | retry push, re-run, follow-up |
| `waiting on producer deploy` | every gating check green except the cross-repo compat one | re-run, follow-up |
| `needs you` | a verdict that needs a human, or a refresh the app declined | re-run, follow-up, kill |
| `failed` | `treepad.New` failed (hooks, disk, base unresolvable), or a run died with nothing for the factory to continue from | re-run, follow-up |
| `verifying` / `waiting to verify` | the factory's command step (the repo's `verify_command`) is running, or queued for a slot | none |
| `built` | the factory returned `Done` and delivery has not yet pushed | none |
| `parked` | the factory returned `Park(reason)`: it is out of fix rounds or cannot continue | re-run, follow-up |
| `push failed` | push or `gh pr create` failed | **retry push** (no agent), re-run, follow-up |
| `push refused` | the push touched a protected path (ADR 23) | retry push, re-run, follow-up |
| `withdrawn` | this row ran, and either its own PR or its parent's was closed unmerged; the label reads "PR closed" | re-run, follow-up, remove worktree |
| `cancelled` | authorised then cancelled before launching | launch |
| `merged` | PR merged | remove worktree |

**A row that has ever run never returns to `blocked`** (invariant 19) — `blocked` means
"nothing to cut from, unauthorised", and a row with a worktree, commits and possibly an open
PR is neither. A conflicting peer holds the push (`push pending`) and a closed PR reads
`withdrawn`.

`checking` exits to `needs you` if no rollup matching the pushed tip appears within a
bounded wait — **counted only over ticks whose observe phase succeeded** (a GitHub outage
must not walk every in-flight row to `needs you` at once), and clocked from `pushed_at`.

**A wedged agent is not a state the app can compute.** Liveness is a pid check by design; an
agent stuck inside a 40-minute tool call is indistinguishable from one working. The page
shows each running row's elapsed time and pgid, and `kill` is one click.

Verbs: `launch` · `re-run` (a new pass in the same worktree, under the current factory revision) · `refresh` (§4a) ·
`retry push` (re-run the push step alone — a push failure is auth or non-fast-forward, and
relaunching an agent to retry a network operation spends the wall for nothing) ·
`follow-up` (a message to the factory, §5a) · `abort` · `cancel` ·
`kill` (`-pgid` SIGTERM → SIGKILL) · `remove worktree` (`treepad.Remove` with `Force`, only with MERGED
PR state or on a `withdrawn` row the user clears). Worktree path, pgid, base and
elapsed time render as plain text so a terminal session is a copy-paste away.

The page shows **stack depth and merge order**, and — because a localhost page is invisible
to the reviewer who actually merges — the app also writes the order where the reviewer is:
**each stacked PR's body carries a "Merge after #N" line** (via `gh pr create --body`
augmentation of the factory's body). `gh pr create --base` makes an ordinary PR, not a GitHub Stack
(Stacks exist only via the `gh stack` CLI — treepad ADR 0003), so without this line a
reviewer sees a correct diff against a branch name they don't recognise and no ordering at
all.

### 5a · The lifecycle and the factory

Every finer state above refines exactly one **lifecycle** state, mapped in derive's state table
beside its glyph. The lifecycle is dispatch's, and the factory owns only what happens inside
Building (`docs/adr/0001-command-centre-dispatches-factories-implement.md`):

```
Blocked → Ready → Building ⟲ → Built ─┬─ auto repo ───→ In review → Settled
                     │                 └─ manual repo → Awaiting raise ─┘
                     └→ Parked ⇄ (re-run, message)
          In review → Building   (feedback: red CI, review comments, a conflict)
```

`awaiting_pr` keeps its wire name because stored `state_entered` events carry it; its label is
"Awaiting raise". `Stage` stays beside `Lifecycle` for Insights' stage timing.

**`Next(history, input?) → Run(step) | Done(title, body) | Park(reason)`** is the whole
factory interface, and one generic interpreter implements it over a revision's steps and
rules. It is pure and deterministic, so derive calls it every tick and stores no current step.
The factory decides whether a step passed, how many fix rounds remain, which step takes a
message and which step's output is the pull request. The app guarantees one worktree per
ticket on its base branch, at most one live step per ticket, runs that survive a restart and
handoffs passed forward. It never reruns CI, composes a fix prompt or picks the step that
takes a message.

**Input** reaches `Next` from dispatch: an owner message, review comments, a red CI log or a
conflict. A message to a live step cancels that run first. The factory resumes a session or
starts a fresh run (`docs/adr/0018-a-conversation-continues-by-resume.md`), and each input is
recorded on its run (`input_kind`, `input_key`). Feedback after the PR opens returns the
ticket from In review to Building.

**Steps and runs.** A step is a command step (`setup` or `verify`, run in the worktree; an
unset command records a skipped run with exit 0, so the step list never changes with repo
settings) or an agent step (model, tools, prompt, whether it writes a handoff and whether it
resumes). Each execution is one run. An agent step starts from a fresh context: the ticket plus
the handoffs before it, files at a path the app names outside the git tree.

**Registry and configuration.** The factory service owns `workflows`, `workflow_revisions`,
`workflow_steps` and bindings, and writes them directly as configuration, never through the
loop (`docs/adr/0008-the-loop-owns-reconciled-state.md`). `ccx workflow apply` validates a
bundle and adds a revision only when its content hash changes. The reconcile service owns
`launches`, `launch_tickets`, `runs` and `events`, which only the loop writes.
`workflow_revisions` are kept because traces and Insights read them
(`docs/adr/0017-history-is-kept-only-where-something-reads-it.md`).

**Harness.** Agent steps run through `adapter/harness`, one interface that spawns a step,
resumes a session, reports liveness and yields the run's outcome, transcript and usage
(`docs/adr/0004-claude-code-is-the-one-harness-behind-a-seam.md`). Only
`adapter/harness/claude` parses Claude's output or names its flags; the demo implements the
same interface.

**Traces.** A ticket's trace is the domain record of its runs: each run's step, revision,
input kind and evidence, plus the `step_queued`, `factory_done`, `factory_parked` and
`input_received` events. The session page, `ccx` and Insights read it from Postgres. Spans,
logs and metrics for an external collector are a separate concern.

## 6 · Reserved

Section numbers are stable, so this one stays empty.

## 7 · What "done enough to push" means, and who can push at all

The app runs no tests of its own. Local testing is the factory's business: its steps may run
the suite, and a command step runs the repo's `verify_command`, with the factory deciding
whether the step passed (§5a). CI is the correctness gate, and the app's contribution is to
read it precisely (§8) rather than to duplicate it.

**Two boundaries, not one.** The push denylist alone does not confine an agent: agents arrive
with their own pre-approved push. `support-app/.claude/settings.json` is *tracked* (in every
worktree via git) and allows `Bash(git:*)`, `Bash(gh pr:*)` — which includes `gh pr merge` —
and `.claude/settings.local.json` is in treepad's `[sync] include` and allows `Bash(node *)`.
The app "never merges" is worthless while an agent it launched can.

**Boundary 1 — the run.** Every agent step the harness spawns passes an **app-owned settings
file** (`Spec.SettingsPath`, which the Claude adapter passes as `--settings`) whose `permissions.deny` blocks `git push`, all of `gh`, and
network fetch tools. Deny rules take precedence over the repo's allows, so the tracked and
synced settings become harmless without breaking the human's own worktree workflow. The
app owns pushing; the agent has no legitimate need for either. (Invariant 17.)

**Boundary 2 — the push policy.** Per-repo, in `.command-centre.toml` — the executing surface is
repo-shaped and a global list cannot cover it. The default set, applied to every
repo: `.github/**`, **`.mergify.yml`** (repo root — outside `.github/`, and it is the file
the app's own verdict predicate is transcribed from; an agent edit to it de-syncs invariants
11–12 silently and its `label=bypass` + body-checkbox rule skips all checks, with the body
half writable by the factory, which supplies the PR body), `CODEOWNERS`, `**/package.json` (six
tracked files match in `support-app`, two with postinstall hooks — root-equality misses
them), lockfiles, `pnpm-workspace.yaml` (carries `patchedDependencies` — code injected into
`node_modules` at install — and the registry the `.npmrc` token is sent to), `.npmrc`,
`.env*`. A repo adds its own entries in `.command-centre.toml`. `pnpm install` is the first step of
every required check, with a live secret in env — install-time execution is the shortest path
from an agent diff to a credential, which is why the config surface is listed, not just the
workflow directory.

**The policy has two tiers** ([ADR 14](../adr/0014-protected-paths-push-and-are-shown-loudly.md)).
A diff touching a **denied** path (`.command-centre.toml`, `.mergify.yml`, `.env*`, `.npmrc`) is
never pushed: that row goes `push refused` with every offending path listed, and the refusal lands in
`events`. A diff touching a **protected** path (`.github/**`, `CODEOWNERS`, `**/package.json`,
lockfiles, `pnpm-workspace.yaml`) pushes normally, and its PR is labelled `cc-protected`. The
paths are recorded on the push and flagged on the board, the session page and the PR body. A repo adds to
either list, moves a default from deny to protect with `protect`, or keeps the stricter behaviour
by listing protected defaults in `deny`.

**The predicate copy gets a staleness detector.** The app records `sha256(.mergify.yml)`
beside each repo's predicate; when the file's hash no longer matches, green verdicts are
suppressed to `checking` with reason `check config changed` until the user re-confirms the
predicate (updating the stored hash). Silent staleness becomes a visible row. (Same move as
the base SHA.)

## 8 · Config and on-disk layout

Code layout is in `AGENTS.md`. The daemon config (`cc/config.toml`) holds `max_agents` and `port`; each
repo's stacking flag, CI predicate and push-policy additions live in `.command-centre.toml`
([ADR 5](../adr/0005-repos-are-tracked-and-carry-their-own-settings.md)).

```
~/Library/Application Support/command-centre/plain/     mode 0700
  command-centre.lock                 flock target
  runs/<run-id>.jsonl                 agent stdout, one file per run
```

The run logs are **not** under the workspace directory because the worktrees are its
siblings: from any worktree, `../.claude/` is a same-uid writable path to every composed
prompt and every other agent's tree.

The pure packages (`services/reconcile/derive`, `delivery`, `workflow` and `verdict`) import no
`os/exec`, no `database/sql`, no `net/http`, and `derive` imports only `delivery`, `workflow`,
`spend`, `verdict` and `kernel` (`docs/adr/0010-only-derive-derives.md`), enforced by depguard.
In Go a package is the unit of dependency; a pure *file* in an impure package stays pure only by
convention.

**The predicate grammar** is `all_of` / `any_of` / **`not`** / `success` / `skipped` /
`absent_ok`. Verified against both files:

- `support-app`'s five names plus the Linear `any_of` are correct (re-verified).
- `services`' names are `Lint`, `Typecheck`, `Unit Test`, `Generated files up-to-date`,
  `Integration Tests Passed`, `Local Integration Tests Passed`; deployment is
  `("Deploy / Deploy SST Stage" | "Deploy / Deploy PR Stage" | ("Evaluate" && skipped "Deploy"))`;
  the Linear branch is a **four**-way `or` — its first arm is `author = dependabot[bot]`, a
  PR attribute, transcribed as a rollup-independent flag on the snapshot, which is why the
  grammar needed `not` and a non-check escape hatch rather than pretending the "check
  subtree" is purely checks.
- `Lint GitHub Actions / Lint` is path-filtered; Mergify's real clause is a **negation**
  (`-check-neutral AND -check-pending AND -check-failure`). `absent_ok` approximates it with
  defined semantics: **an absent check with `absent_ok` reads `pending` until the bounded
  wait elapses, then `passing`** — never green from a young snapshot, which would reopen
  per-check the hole invariant 11 closes at the rollup level.

**`verdict/` is pure over a normalised snapshot, not gh's JSON.** Its inputs, honestly
listed: the reduced check map (latest per name — §3.2), `headRefOid` vs the pushed tip, the
recorded base SHA vs `origin/<base_branch>`'s tip (stacked bases only, §4a), whether the
base is the default branch, `pushed_at` and now (the bounded wait), and the config-hash
match (§7). Every case above is a table test.

**There is no retry-pending rule.** The rollup exposes no attempt data and the retry
workflow's runs attach to `main` commits, so such a rule would have no input. Red is red;
`re-run` and `re-check` are the verbs; automating it lives in §12 with its conditions.
`services`' auto-retry means a red there may self-heal — accepted, named in §13.

**Reading Mergify's own merge-protection check-run instead does not work** — verified
with live data: it reports FAILURE on PRs whose every gating check is green, because it
folds in `#approved-reviews-by>=1`, `-draft`, `-label=WIP` — each false exactly when the app
wants to say `review me`.

Tables and columns are defined by `internal/store/migrations`; the generated access layer is
`internal/store/ccdb` ([ADR 21](../adr/0021-services-around-a-reconcile-core.md)). Status is
**derived** (§5); there is no status column to go stale. Truth is DB ∪ worktrees ∪ the PR
snapshot, re-derived each tick.

**Postgres**: **only the loop goroutine writes** — HTTP verbs
insert `intents` the next tick consumes. That closes the race where a `cancel` lands between
unlock and launch and the tick spawns from a launch the user had just cancelled (the flock is
per-process and both writers shared the process), makes every verb idempotent, and is why a
per-agent exit-collecting goroutine is not needed (§3).

Agent stdout is **redirected to a file**, never piped. An app crash leaves the fleet alive;
a restart takes the flock, re-reads `runs`, re-checks each pid with `ps -o stat=,etime=` plus
the start-time match (invariant 6, §9), and carries on mid-run. Spawn with `Setpgid`; cancel with a custom
`Cancel` signalling `-pgid` SIGTERM then SIGKILL, because `exec.CommandContext`'s default
signals one pid and `claude -p` spawns tool subprocesses that would otherwise orphan holding
the worktree.

The page shows **tick age and the last tick error**: they are the only signal separating
"quiet because nothing needs doing" from "the loop died an hour ago", and a level-triggered
design has no other way to say so.

## 9 · Invariants

Numbered so each can become a test.

1. The app pushes only branches it created, only when the local tip differs from the last
   pushed tip, and only when the diff against the branch's recorded base clears the repo's
   push policy. Push is a reconciliation (§3.8): a dead run's commits, a re-run's commits
   and a refresh's merge commit all ship through it. A refused push is `needs you` with the
   offending paths listed.
2. The app never merges a pull request, never applies `ready-to-merge`, and warns on any
   non-`main`-based row carrying that label (both repos will squash such a PR into its
   *parent*, checks unseen).
3. The app never deletes a worktree that is dirty or holds unpushed commits.
4. The app never performs a git write (merge, reset, branch move) in a worktree with a live
   run or an unresolved merge.
5. The app's treepad surface is `treepad.New`, `treepad.Remove` and `treepad.List`; it never
   calls `tp batch sync`, `gh stack init/add/submit/modify/rebase/sync`, or any rebase;
   worktree paths come from the worktree list, never from a reimplemented derivation.
6. Liveness is `ps -o stat=,etime= -p <pgid>` plus a start-time identity check, not
   `kill(-pgid, 0)`: on Darwin, `kill(-pgid, 0)` against a process
   group whose leader has become a zombie returns `EPERM`, not `ESRCH` — exactly the moment
   liveness must report false — and BSD `ps` has no `etimes` keyword at all, only the `etime`
   format GNU and BSD `ps` share. A `Z` stat from the same `ps` call also means dead, zombie
   or not (`internal/loop/runner_unix.go`). No timing rule ever marks a run dead.
7. A run's evidence comes from artifacts — exit code, commits since **that run's** recorded
   baseline SHA and handoff text — recorded as data, never from the absence of events. The
   app records evidence and the factory's `Next` interprets it; `Next` is not called while
   the ticket has a live run.
8. The tick starts a ticket's first run only for a ticket that is unlocked, belongs to an
   `active` launch, whose recomposed prompt hash matches the hash recorded at authorisation,
   and has no prior run. Later steps come from the pinned factory's `Next`; every re-run is a
   user verb. A launch pins one workflow revision and a pass keeps the revision of its first
   run (§4b).
9. One app instance per workspace (flock on a lock file in the state dir; the database is a
   server, so there is no file to lock); within it, only the loop goroutine writes the DB —
   verbs are queued intents.
10. A tick whose `git fetch` or `gh` read exited non-zero applies no GitHub-derived
    transition and launches nothing; the failure is recorded and the page shows tick age.
    An empty PR list is data only from a zero-exit call. `checking`'s bounded wait advances
    only over ticks whose observe phase succeeded.
11. A CI verdict is computed only over the repo's configured predicate, from a normalised
    snapshot (latest completed run per check name) whose `headRefOid` is the pushed tip or
    descends from it (a hand-pushed fix; a new descendant head restarts the bounded wait, and
    `adopt-head` records the live head as the pushed tip), and — for a stacked base only,
    never one based on `main` — whose recorded base SHA matches
    `origin/<base_branch>`'s tip. An empty or absent rollup is never green; an absent
    `absent_ok` check is `pending` until the bounded wait elapses; a green verdict is
    suppressed while the repo's `.mergify.yml` hash no longer matches the one the predicate
    was written against.
12. `waiting on producer deploy` is entered only when the configured compat check is the
    sole red required check and every other required check is green.
13. Reserved. Invariant numbers are stable, so the gap stays.
14. Draft state, CI verdict and unlock are re-derived every tick — facts are stored, labels
    are derived, nothing is latched.
15. Every worktree is cut with an explicit `--base origin/<base_branch>` resolved from a
    snapshot fetched (with `--prune`) on the same tick.
16. A task with one stacking blocker whose PR is OPEN launches with base = the blocker's
    branch when `stacking` is on, and base = `main` otherwise; a MERGED blocker always
    yields base = `main` (the branch is deleted on merge); a task with two or more stacking
    blockers launches only when every one is MERGED, base = `main`. Gating (cross-repo)
    edges never affect unlock or the base.
17. Every run is spawned with an app-owned `--settings` file denying `git push`, all of
    `gh`, and network fetch tools; no run inherits `ANTHROPIC_API_KEY`; no run uses
    `--bare`.
18. The HTTP surface binds `127.0.0.1`; every mutating verb is POST-only; a request whose
    `Origin` is absent or mismatched, or whose `Host` is mismatched, is rejected.
19. A task that has ever run never returns to `blocked`; a conflicting peer holds its push and a closed PR is `withdrawn`.
20. Intent is recorded before every outward effect, and effects are reconciled from the
    world: an existing open PR for a branch is adopted, never duplicated; worktree existence
    is read from git, never inferred from run rows.

## 10 · Required upstream and workspace changes

**treepad — landed in v0.6.0.** The library exposes `New`, `Remove` and `List`. `Remove`'s
`Force` skips only the ancestor check, which `merge_method: squash` fails for *every* merged
ticket; `ErrDirty` and `ErrUnpushed` still refuse. The app always passes `Force`, and decides
beforehand whether the branch is proven removed (ADR 7).

**Workspace config (plain, private gitignored files) — two one-liners, take them now:**

- Delete `.env` from both repos' `.treepad.toml` `[sync] include` lists. A no-op today
  (neither repo has a root `.env`) and a latent secret-copy tomorrow. Note the file that
  *is* both secret-bearing and synced is `support-app`'s `.env.development.local` — it stays
  synced (worktrees need the local override to boot) and is covered by boundary 1 (§7): the
  agent's settings deny the exfiltration paths, and `.env*` is in every push policy.
- No change needed for `.claude/settings.local.json` in the sync list: invariant 17's deny
  file takes precedence over its allows.

**No treepad Activity-file change is required — the app does not touch the file at all.**
Every treepad reader — the launch keys, the run-state column, the log pager — is gated on
**Batch/manifest membership**, and this design writes no manifests, so the file would be read
by nobody while forcing the app to reimplement `launcher.ActivityPath` + `internal/slug`
across a repo boundary. The app's double-launch guard is invariant 8 (its own DB) plus
invariant 9 (the flock). If the app ever starts writing manifests, that is the trigger to
revisit — and the cheap upstream form is a three-line exported `batch.ActivityPath`.

## 11 · Verified external behaviour this design relies on

Verified 2026-08-22 against source, config, live PRs and the GitHub API.

**treepad**

- `treepad.New` takes `Base`, the ref to branch the new worktree from; it resolves it with
  `git rev-parse`, does no fetch, and **a bare parent-branch name resolves only if a local
  branch exists**, hence `origin/<base_branch>` always (§4). A branch cut from `origin/<base>`
  tracks it as its upstream.
- `treepad.Remove` with `Force` skips the ancestor check only; `ErrDirty` and `ErrUnpushed`
  still refuse (§10).
- treepad never fetches before cutting; its only `git fetch` is
  `internal/treepad/restack.go:87` (a member's own branch). Hence observe step 1.
- `RestackDecision` (`batch/restack.go:26`) compares a branch against its own upstream,
  never its base — blind to the moved-base case, which is why the app compares base SHAs
  itself. `restack`'s *other* job — fast-forwarding a branch to its own upstream — is the
  precondition `refresh` and `re-run` carry explicitly (§4a).
- `MergedBranches` is ancestry-based (`for-each-ref --merged`) — useless post-squash, hence
  PR-state evidence for teardown. `tp prune` iterates every worktree unfiltered; unused.
- Every Activity-file reader is Batch-gated (`tui_batch.go:26-28,136-176`,
  `tui_update.go:369-371`); with no manifests, `tp ui`'s 60-second `Reconcile` cannot see or
  act on app worktrees.
- `[sync]` supports `!` exclusions (`internal/sync/sync.go:246-256`).

**GitHub / gh / Mergify**

- `gh pr list` defaults to `--state open --limit 30`; `statusCheckRollup` is valid on the
  list command; rollup entries carry no per-entry oid and no attempt data; `headRefOid`,
  `baseRefOid`, `isDraft` are selectable top-level fields. One check name can appear many
  times per head SHA with conflicting conclusions (observed ×5, mixed CANCELLED/SUCCESS).
- `gh pr create --base` takes a **branch name**; `--fill` fills title/body from commits;
  `gh pr edit --base` exists (the retarget verb).
- Both repos, server-side (API): `delete_branch_on_merge: true`;
  `allow_merge_commit: false`; `allow_rebase_merge: false` (squash is enforced, not just
  configured). The app re-asserts this on every configured repo at startup and refuses to
  start on a violation (`internal/loop/repocheck.go`).
- Both `.mergify.yml`s: `base=main` is the first `common_checks` condition (stacked PRs
  never enter the queue); `update_method: merge` (the queue merges, it does not rebase);
  `batch_size: 4`; a no-base-condition "Merge when ready" rule on `label=ready-to-merge`;
  a 14-day stale-close rule with a `keep-open` escape; `merge_protections` reported via
  check-runs and folding in approvals/draft/WIP (confirmed FAILURE on live all-green PRs).
- `services` auto-reruns failed itest shards while `run_attempt < 4`
  (`itest-retry.yml:20-31`); those reruns are invisible in PR rollups.
- Re-parenting fires `pull_request: edited`; the only workflows listening are the
  `linear-issue` ones (a required check) — no *test* workflow re-runs on retarget, which is
  why a stacked verdict must expire on base movement. A `refresh` push fires `synchronize`
  and re-runs everything.
- `git push`/`gh pr create` appear nowhere in implement, code-review or tdd, so a factory built
  from them never pushes — the app genuinely owns pushing (ADR 13).

## 12 · Deferred, with re-entry triggers

| Deferred | Re-enter when |
|---|---|
| The planner and plan gate (ADR 3, planned) | a spec-first feature is worth breaking into tickets inside the app; until then tickets are imported from the tracker |
| A configurable model per step, as the set each harness approves (ADR 4) | a second harness is added |
| Detecting producer deploys automatically | `waiting on producer deploy` rows sit unnoticed |
| Automating the retry-pending distinction (`services` itest) | red-that-self-heals parks rows often enough to annoy; mechanism is `gh run view <id> --json attempt,status` per red row — a priced second call, not a free field |
| Scope containment / `quarantined` | you reject PRs for drive-by edits often enough to notice |
| Automatic `refresh` on a `base moved` row | you click it every time. Gate on no live run (inv. 4 already forbids the dangerous case) |
| Poll/act split — at most one PR read in flight per repo, loop reads the last snapshot + age | tick duration becomes visible (observe measured ~6s/repo) |
| `gh stack link` for reviewer-visible stack structure | reviewers ask for more than the "Merge after #N" body line. The defect was treepad's unscoped *caller*, not the mechanism — the app would be scoped by construction |
| Generating the predicate from `.mergify.yml` (YAML-alias parser) | the hash detector (§7) fires more than twice; the boolean grammar is already the parse target |
| Adaptive rate-limit governor | you hit rate limits often enough to notice. Until then `max_agents` is the knob |
| `POST /tasks` | you want to add a ticket without re-running `to-tickets` |
| Slack / OTel / Datadog egress | a localhost page is not enough. Tick-age and last-error are already page fields; `GET /insights` (docs/adr/0019-spend-is-a-share-of-the-subscription-windows.md) answers the same question for mechanical run spend without leaving the box, so this row is only the external-egress half — a ping or a trace leaving the process — not observability in general |
| An inbox — one channel for a decision the agent cannot make: a `waiting on you` state, the question and the reply as rows, answering resumes the run | an agent guesses wrong, or a `failed` run turns out to have been an unanswerable question, more than once. It is the app's **first tool grant**, so invariant 17 flips from a denylist to an explicit allowlist on the same change; it removes one *cause* of an apparently-wedged run (limit 2) without detecting one |
| MCP permission-prompt loop | denied permissions become a common failure mode |
| TUI | the HTTP page is demonstrably the wrong shape |
| Chain depth cap or warning | rebase churn from deep chains shows up in practice (a ~4-deep flag already ships in `to-tickets`' guidance; the page shows depth as information) |
| Parent decision-trace into descendant prompts | descendants re-litigate decisions their parent already made |
| Retention on run logs / worktree disk | disk pressure is noticed. Worktrees measure ~2–4 GB each under `[sync]`; prune run logs on `remove worktree` |
| Multi-machine: other machines as execution targets of the one Daemon (one store, one loop), never peer daemons | a second machine (the Mac mini) is ready to take tickets. Until then the Daemon binds 127.0.0.1 with no auth, and the remote runner, its transport and its auth get their own design |

## 13 · Known limits accepted

1. **Cross-repo consumers are red until the producer deploys**, and the app's only response
   is to name the state correctly (`waiting on producer deploy`).
2. **The app cannot tell a wedged agent from a working one** (§5). The page shows elapsed
   time; the judgement is the user's. An agent silently stuck on a decision it cannot make
   is indistinguishable from a wedged one today — the inbox in §12 removes that cause, not
   the limit.
3. **`.env.development.local` is synced into every `support-app` worktree.** It is the local
   override worktrees need to boot, so it stays; the mitigations are invariant 17 (the
   agent's deny settings) and the `.env*` push policy. The no-op `.env` sync lines are
   deleted (§10). `support-app/.npmrc` is tracked and holds a registry token — a repo fact
   the app cannot fix; rotating it to the `${TIPTAP_PRO_TOKEN}` interpolation CI already
   uses is recorded here as the team-side fix.
4. **Stacking on open PRs means a red parent's descendants do not have its fix.** The app
   detects it (`base moved`), names it, shows the parent's verdict on the row and in the
   launch preview, and offers `refresh`. Deliberate throughput trade — the reason the design
   exists. Nothing *forbids* launching on a red parent; the preview makes it a line you read.
5. **A red on `services` may self-heal** (auto-retried itest shards) and the app cannot see
   the retry (§8) — so `needs you` there can fire on a red that clears in minutes. Accepted:
   the row has a verb, and automating the distinction is priced in §12.
6. **Squash-merge is server-enforced**, which is what makes merge-don't-rebase free (§4a).
7. **`tp prune` is unusable for this workflow** (unfiltered, ancestry-based); the app uses
   `treepad.Remove` with `Force` and PR-state evidence instead.
8. **Merge order lives in the PR body, not GitHub's stack UI** — `gh pr create --base`
   makes ordinary PRs, and real Stacks exist only via the `gh stack` CLI, which stays out
   (§12).
9. **Mergify's queue never sees a stacked PR** (`base=main` gates it), so merge-time
   integration happens only after the app's retarget step. The remaining untested half —
   auto-retarget timing on branch deletion, and queue behaviour on a just-retargeted child —
   wants a spike: one hand-made two-PR stack, merge the parent, watch `baseRefName`, then
   queue the child. Hours, no code. A second spike: confirm a `--fill`'d PR from an agent
   branch passes the required Linear check — if not, every PR parks in `needs you` and the
   branch-naming convention needs settling first.
10. **Ticket precision is inside the correctness surface** and nothing checks it.
11. **Latency and shared CI capacity are the wall, not GitHub API quota.** The PR snapshot
    costs ~1 GraphQL point per call (~14% of quota at three repos); what actually bursts is
    tick duration (§3) and `services`' PR-stage pool — a team-shared resource `max_agents`
    should be chosen against, since one parent fix can trigger four descendants' full check
    sets.
12. **A second workspace doubles concurrency silently** — `max_agents` and the flock are
    per-workspace; the subscription limit is per-account.
13. **`GET /insights` plots one panel, static per load, with no drill-down.** One dot per merged
    ticket, not one bar per day: a ticket's weight is every run disposed before its own
    `pr_merged` event, all kinds summed (`cost_usd`, nullable and provider-computed, docs/adr/0019-spend-is-a-share-of-the-subscription-windows.md),
    converted to a percentage of the week by the same trailing-fit `usage.Factor` the masthead
    gauge already applies to its own cost (CC-313), not a dollar axis — dollars alone
    say nothing about how much of the subscription a ticket actually spent. A withdrawn ticket that
    never merged contributes only to the one waste total, never its own point, because
    remove-worktree withdraws a merged-and-tidied ticket too and the `pr_merged` event, not
    `withdrawn_at`, is what tells the two apart. Not quality or hallucination rate — nothing exists
    yet that can score a run, so those judgements stay out (the run-insights plan preamble).
    The page does not poll: a ticket merging while it is open shows up only on reload, deliberately,
    since the underlying data changes at most a few times a minute and a five-second poll would buy
    nothing. There is no breakdown by task or feature yet, only the fleet-wide series. More panels
    land one at a time against the same query; this one exists to show whether spend per ticket is
    trending down after a change, not just that spend happened.
