# 3. Factories and planners are applied apart, and a factory is bound to a repo, project or feature

**Date:** 2026-12-15 · **Status:** accepted

## Context

Work reaches Command Centre in two shapes. The owner's own work starts from a spec, a PRD, which a
planning step breaks into tickets. At the owner's employer people write tickets by hand. Both end as
a feature: a ticket DAG closed under `blocked_by`
([ADR 6](0006-a-feature-is-closed-under-blocked-by.md)).

How work is planned varies more between people than how it is implemented, so fixing one planner in
Command Centre would be an opinion about the SDLC, which
[ADR 1](0001-command-centre-dispatches-factories-implement.md) rules out. The two are also chosen at
different times: a planner when a plan starts, a factory when a ticket launches.

## Decision

- **A factory and a planner are separate documents.** `kind: Factory` says how a ticket is
  implemented and `kind: Planner` how a spec becomes tickets. A user may keep several of each, and a
  factory and a planner may share a name. Both are YAML applied into the registry with `ccx apply`
  and previewed with `ccx preview` ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)).
- **A planner turns a spec into a ticket DAG.** A planner is a list of agent steps, run in order by
  the loop through the harness, one at a time, in a scratch directory under the runs directory with
  the spec written beside it. Its steps take no command, judgement or verdicts. The last one writes
  `plan.json` against `ccx schema plan`: tickets with keys, repos, titles, bodies and `blocked_by`
  edges, each edge a key in the plan or an existing ticket's URL. A plan with a missing key, an
  unknown blocker or a cycle is refused, as is a step that exits non-zero.
- **The spec travels with the plan.** `ccx plan <feature> --spec <path or URL>` uploads the spec's
  text, and the plan stores it beside the planner and revision that ran. `--planner` names the
  planner; without it the built-in `planner` runs. Bindings do not choose a planner.
- **A plan waits for a human.** A proposed plan shows on its plan page as a feature graph with each
  ticket's body. Its verbs are approve, request changes and discard, in the app and as
  `ccx plan approve`, `request-changes` and `discard`, queued as intents the loop applies. Request
  changes discards the proposed version and starts a new one from the spec, the owner's note and the
  previous plan. A bad breakdown is copied into every later wave, so the plan gate is the cheapest
  place to catch it.
- **Only an approved plan reaches the tracker.** On approval Command Centre files each ticket as a
  GitHub issue labelled with the feature, links the `blocked_by` edges, marks the plan filed and
  imports the feature through the usual path. If filing fails the plan returns to proposed. A
  planner that filed issues itself was rejected, because a discarded plan would leave them behind.
- **Hand-written tickets skip the planner.** They are imported from the tracker directly. Dispatch only ever sees a
  validated ticket DAG and does not know which path produced it.
- **A factory is bound to a repo, a project or a feature.** A binding names only a factory. It is
  applied as a `kind: Binding` document or with `ccx bind` and `ccx unbind`, and stored as
  configuration ([ADR 8](0008-the-loop-owns-reconciled-state.md)). Resolution runs feature, then
  project, then repo, then the default, per ticket, at launch and again at re-run
  ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)). A project is a named set of repos, so
  a polyrepo setup binds once. The default binding can be rebound but never removed.
- **A planner is fixed when it starts**: the plan pins the planner's revision, and every planner run
  records it.
- **`ccx/v1` is still read.** Its `kind: Workflow` document holds a factory and an optional planner
  in one revision, and each is current under the document's name.
- The built-in `planner` has two steps modelled on the owner's skills: `to-plan` writes a sliced
  plan from the spec, and `to-tickets` turns it into `plan.json`.

## Consequences

A team that writes tickets by hand loses nothing, and a spec-first user gains a planner without
dispatch changing. A planner no longer needs a factory to be valid. A spec-first feature has two
human gates when its repo raises manually: the plan and each raise. Bindings are configuration, read
at launch and never by the loop's reconciling, so "scope" keeps its view-filter meaning
([ADR 7](0007-scope-is-a-view-concern.md)). Filing issues is the one write Command Centre makes to
the tracker, and only on the owner's approval.
