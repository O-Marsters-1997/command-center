# 14. Pushes pass a deny and protect path policy

**Date:** 2026-11-17 · **Status:** accepted

## Context

A single tier of push policy refused any diff that touched a policy path, which made legitimate work,
such as deleting a CI workflow or editing a lockfile, pushable only by hand outside Command Centre.
Some paths really must never be pushed by an agent: its own policy, the verdict predicate's source,
and secrets.

## Decision

**A denied path refuses the push. A protected path pushes normally and is shown loudly.** Protected
paths add no hold, no approval and no new state; they change only what the views and the PR show.

- Default deny: `.command-centre.toml`, `.mergify.yml`, `.env*` and `.npmrc`. A deny refusal records
  every matching path and the rule it hit, and the session page shows them as its reason.
- Default protect: `.github/**`, `CODEOWNERS`, `**/package.json`, the lockfiles and
  `pnpm-workspace.yaml`.
- A repo's `.command-centre.toml` takes `deny` and `protect` lists. `deny` adds patterns. A `protect`
  pattern equal to a default deny pattern moves it to protect for that repo, except
  `.command-centre.toml` itself, which is always denied. A path matching both lists is denied.
- Delivery classifies each changed path at push time and records the protected ones, with each one's
  rule and line counts, on the push row. Derive reads the highlight from the latest push.
- A ticket whose latest push has protected paths shows a `protected` flag on its row and in the rail.
  The session page lists each path with its rule and counts. The PR body gets a "Protected paths"
  section and a `cc-protected` label.

A held push with an approve verb was rejected: it adds a state and a stored approval for a review the
PR already offers. A per-ticket deny override was rejected because it puts a policy decision on a
launch form.

## Consequences

Install-time code and workflow edits reach CI as a draft PR without a human reading them first; review
in the app and on GitHub is the control. A repo that wants the stricter behaviour lists the protected
defaults in its own `deny`.
