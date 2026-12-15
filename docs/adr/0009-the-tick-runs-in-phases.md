# 9. The tick runs in phases

**Date:** 2026-10-06 · **Status:** accepted

## Context

A tick that interleaves reading and acting puts each step wherever an earlier step's side effect
happens to be visible, so reordering one means re-deriving by hand. A step that queries the store
whenever it likes cannot say which version of the truth it acts on.

## Decision

A pass runs in named phases. Each phase reads one load of the store or one Frame made at its start,
never the store itself. Building a Frame loads the store once, with the recent settled snapshots.

0. **Prune** runs first and deletes expired history, run files and samples
   ([ADR 17](0017-history-is-kept-only-where-something-reads-it.md)). It reads nothing the later
   phases derive from.
1. **Intake** reads a plain load: track, import, edit-ticket and launch pause intents.
2. **Observe and absorb** read a second plain load. Observe reads GitHub, git and process liveness.
   Absorb records what already happened: cancels, kills, follow-up interrupts, run disposition with
   its spend reads, verdict transitions, merge and first-CI events. It spawns and pushes nothing, so a
   run a kill stops is disposed in the same pass.
3. **Verbs** read the first Frame, built after absorb. They run the operator's verbs, with retarget
   after the spawning verbs and before refresh, so a refresh never repeats a restack. Raise and
   retry-push compare against the branch's real git tip, so a tip that moved earlier in the pass is
   refused.
4. **observeLocal** re-reads local tips, worktrees and spawned runs' liveness. It does not call
   GitHub.
5. **Automatic** reads the second Frame, built from that observation: the overdue kill, push, the
   draft gate, launch and the next factory step. An overdue run is killed here and disposed on the
   next pass.
6. A third Frame is built at the end of the pass and published, so every view shows what the
   automatic steps did. Nothing in the pass reads it.

The loop declares its own `reconciler` interface with `Load`, `Frame` and the writes it calls, and no
other reads, so the compiler keeps a step from reading the store mid-phase. Steps are plain functions
called in order in `RunOnce`, with no slice of steps and no dispatch table. A verb's spawn and an
automatic launch share `max_agents`.

Four things start a pass: the 15-second timer as the backstop, a nudge from a queued verb or an
exiting run, and a wakeup at the Frame's next deadline. Nudges that arrive during a pass coalesce into
one further pass.

## Consequences

A run disposed in absorb is pushed in the same pass. A verdict transition and the first-CI event for a
push made in the automatic phase are recorded by the next pass. A pass makes two plain loads and three
Frames, and each Frame makes its own load.
