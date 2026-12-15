# 15. A manual repo waits for a human to raise the PR

**Date:** 2026-11-17 · **Status:** accepted

## Context

When a factory finished, delivery pushed the branch and opened a draft PR straight away. In the owner's
own repos that is fine. In a shared repo, an overnight run with nobody watching fills it with draft
PRs no human has looked at. Whether a stray PR matters depends on who watches the repo, not on the
launch or the factory.

## Decision

**A repo can make opening a pull request wait for a human.** `.command-centre.toml` takes
`raise = "manual" | "auto"`, default `"auto"`. This is the manual branch of the lifecycle, Built to
Awaiting raise ([ADR 1](0001-command-centre-dispatches-factories-implement.md)).

- A Built ticket in a manual repo with a local tip and no PR is Awaiting raise, under attention. Its
  verbs are raise, request changes and re-run.
- **Raise binds to the SHA you reviewed.** The intent carries `(ticket, sha)`, and the push goes ahead
  only while the local tip still equals that SHA. Any newer commit voids it.
- Raise gates the first push only. Once the PR is open, later pushes go as they do in an auto repo,
  and the draft gate still decides between draft and ready.
- Raise queues an intent and nudges the loop, and the handler waits for the tick that consumes it,
  then returns the PR or the push error ([ADR 8](0008-the-loop-owns-reconciled-state.md)).
- The changes tab renders `git diff origin/<base>...<tip>` with a comment form on each line. Draft
  comments are stored with the tip they were written on. Request changes deletes them and sends them,
  with the owner's note, to the factory as input
  ([ADR 18](0018-a-conversation-continues-by-resume.md)). The factory decides which step handles it.

A manual repo means a blocked ticket waits for your raise of its blocker. Stacking on an unraised
local branch was rejected, because refresh would have to compare local tips, and rejecting a blocker
would leave every descendant built on withdrawn work. A per-launch toggle was rejected because the
question belongs to the repo. Pushing from the handler was rejected because it would put git writes
outside the loop.

## Consequences

An overnight run in a manual repo finishes the unblocked tickets and then waits for you, and the
morning review unblocks the next layer.
