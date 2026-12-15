# 3. A workflow is an optional planner plus a factory, bound to a repo, project or feature

**Date:** 2026-12-15 · **Status:** planned

## Context

Work reaches Command Centre in two shapes. The owner's own work starts from a spec, a PRD, which a
planning step breaks into tickets. At the owner's employer people write tickets by hand. Both end as
a feature: a ticket DAG closed under `blocked_by`
([ADR 6](0006-a-feature-is-closed-under-blocked-by.md)).

How work is planned varies more between people than how it is implemented, so fixing one planner in
Command Centre would be an opinion about the SDLC, which
[ADR 1](0001-command-centre-dispatches-factories-implement.md) rules out.

## Decision

- **A workflow is an optional planner plus a factory.** A user may define several workflows and
  choose between them.
- **A planner turns a spec into a ticket DAG.** Its output passes the same closure check as an
  import, and then waits for a human to approve the plan before any ticket launches. A bad breakdown
  is copied into every later wave, so the plan gate is the cheapest place to catch it.
- **Hand-written tickets skip the planner.** They are imported as today. Dispatch only ever sees a
  validated ticket DAG and does not know which path produced it.
- **A workflow is bound to a repo, a project or a feature.** Resolution runs feature, then project,
  then repo, then the default, per ticket, at launch
  ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)). A project is a named set of repos, so
  a polyrepo setup binds once.
- **A planner is fixed when it runs**, and the plan records its hash.
- The owner's `to-plan` and `to-tickets` skills become the default planner.

## Consequences

A team that writes tickets by hand loses nothing, and a spec-first user gains a planner without
dispatch changing. A spec-first feature has two human gates when its repo raises manually: the plan
and each raise. Bindings are configuration, read at launch and never by the loop's reconciling, so
"scope" keeps its view-filter meaning ([ADR 7](0007-scope-is-a-view-concern.md)).
