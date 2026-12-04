# 12. The tick runs in phases

**Date:** 2026-10-06 · **Status:** accepted

## Context

A tick that interleaves reading and acting puts each step wherever an earlier step's side effect
happens to be visible, so reordering one means re-deriving by hand. A step that queries the store
whenever it likes cannot say which version of the truth it acts on.

## Decision

A pass runs in named phases. Each phase reads one load of the store or one Frame made at its start,
never the store itself.

1. **Intake** reads a plain load: track, import and edit-ticket intents.
2. **Observe and absorb** read a second plain load. Observe reads GitHub, git and process liveness.
   Absorb records what already happened: cancels, kills, follow-up interrupts, run disposition with
   its spend transcript reads and interval fit, verdict transitions, merge and first-CI events. It
   spawns and pushes nothing, so a run a kill stops is disposed in the same pass.
3. **Verbs** read the first Frame, built after absorb. They run the operator's verbs, with retarget
   after the spawning verbs and before refresh, so a refresh never repeats a restack. Raise and
   retry-push compare against the branch's real git tip, so a tip that moved earlier in the pass is
   refused.
4. **observeLocal** returns a new Observation with local tips, worktrees and spawned runs' liveness
   re-read. It does not call GitHub.
5. **Automatic** reads the second Frame, built from that Observation: the overdue kill, push, the
   draft gate, launch and verify. An overdue run is killed here and disposed on the next pass.
6. A third Frame is built at the end of the pass and published, so the board shows what the
   automatic steps did. Nothing in the pass reads it.

The loop declares its own `reconciler` interface with `Load`, `Frame` and the writes it calls, and
no other reads, so the compiler keeps a step from reading the store mid-phase. Steps are plain
functions called in order in `RunOnce`: no slice of steps, no dispatch table. Launch asks
`Snapshot.LaunchAfter(spawned)`, so a verb's spawn and an automatic launch share `max_agents`.

Four things start a pass. The 15-second timer is the backstop: it catches GitHub state and anything
missed across a restart. A nudge starts one at once, from a queued verb or an exiting agent run (the
runner's `OnExit`). A scheduled wakeup starts one at `Snapshot.NextDeadline()`, the earliest hold
expiry or command deadline, which the loop reads from the final Frame of each pass. Nudges that
arrive during a pass coalesce into one further pass.

## Consequences

A run disposed in absorb is pushed in the same pass. A verdict transition and the first-CI event for a
push made in the automatic phase are recorded by the next pass. An overdue run is cleaned up one pass
after it is killed. A pass makes two plain loads and three Frames.
