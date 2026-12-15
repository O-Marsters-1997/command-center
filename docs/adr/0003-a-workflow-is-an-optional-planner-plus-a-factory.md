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
  choose between them. A workflow document holds the factory and, optionally, the planner, applied as one revision
  ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)).
- **A planner turns a spec into a ticket DAG.** A planner is a list of steps like a factory's, run
  through the harness in a scratch worktree of the spec's repo. Its last step writes a plan file
  against `ccx schema plan`: tickets with their repos, bodies and `blocked_by` edges.
- **The spec travels with the plan.** `ccx plan <feature> --spec <path or URL>` uploads the spec's
  text, and the plan stores it beside the planner's hash.
- **A plan waits for a human.** It passes the same closure check as an import, then shows under
  attention as a feature graph with each ticket's body. Its verbs are approve, request changes and
  discard, in the app and in `ccx`. Request changes reaches the planner as input, as a message reaches
  a factory ([ADR 18](0018-a-conversation-continues-by-resume.md)). A bad breakdown is copied into
  every later wave, so the plan gate is the cheapest place to catch it.
- **Only an approved plan reaches the tracker.** On approval Command Centre files the issues with
  their feature label and `blocked_by` links, then imports them through the usual intent. A planner
  that filed issues itself was rejected, because a discarded plan would leave them behind.
- **Hand-written tickets skip the planner.** They are imported as today. Dispatch only ever sees a
  validated ticket DAG and does not know which path produced it.
- **A workflow is bound to a repo, a project or a feature.** A binding is applied as a
  `kind: Binding` document or with `ccx bind`, and stored as configuration
  ([ADR 8](0008-the-loop-owns-reconciled-state.md)). Resolution runs feature, then project, then
  repo, then the default, per ticket, at launch
  ([ADR 2](0002-a-factory-is-a-step-list-fixed-at-launch.md)). A project is a named set of repos, so
  a polyrepo setup binds once.
- **A planner is fixed when it runs**, and the plan pins its workflow revision.
- The owner's `to-plan` and `to-tickets` skills become the default planner.

## Consequences

A team that writes tickets by hand loses nothing, and a spec-first user gains a planner without
dispatch changing. A spec-first feature has two human gates when its repo raises manually: the plan
and each raise. Bindings are configuration, read at launch and never by the loop's reconciling, so
"scope" keeps its view-filter meaning ([ADR 7](0007-scope-is-a-view-concern.md)). Filing issues is
the one write Command Centre makes to the tracker, and only on the owner's approval.
