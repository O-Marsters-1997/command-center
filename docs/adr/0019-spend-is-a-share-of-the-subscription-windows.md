# 19. Spend is a share of the subscription windows

**Date:** 2026-09-27 · **Status:** accepted

## Context

Agents run on a subscription. `total_cost_usd` is an API-equivalent figure nobody pays. The binding
limits are rolling five-hour and seven-day windows. Each `rate_limit_event` in a run's stream reports
account-wide utilization per window in whole-percent steps, so no field says what one session used.
Claude Code's statusline payload also carries both windows' `used_percentage` and `resets_at`, taken
from the account's real usage, whether or not Command Centre is running anything.

What is worth making cheaper is getting a ticket to a merged PR, not any one run.

## Decision

**Spend is a percentage of each window, never dollars.**

- **Readings come from two places.** The loop stores each run's `rate_limit_event`s at disposition,
  and `ccx record-usage`, wired into the user's statusline, posts each payload to the daemon
  ([ADR 20](0020-one-ccx-binary-and-the-cli-is-the-contract.md)). Readings dedupe on `(at, window)`,
  and the daemon drops a statusline reading equal to the latest stored one. `record-usage` swallows
  its errors, gives up after three seconds and drops the reading if the daemon is down.
- **A run's share is its weight times a fitted factor.** Each request is weighted by tokens at API
  rates (input 1×, five-minute cache write 1.25×, one-hour cache write 2×, cache read 0.1×,
  output 5×). The factor is fitted from the
  intervals between readings, weighting every local session transcript in each interval. Readings with
  a large residual are dropped as usage from elsewhere.
- **A run's weight is captured once, at disposition**, for every run including killed ones, stored as
  `cost_usd` in the transaction that records the outcome, and frozen, since run files expire. The
  stream's `total_cost_usd` is never stored.
- **A ticket's spend is every run it needed until its PR merged**, cut off at the merge event. Tickets
  withdrawn without merging are not counted.
- Below a minimum number of samples every value reads Calibrating.

## Consequences

The meters track real account usage whenever any Claude session is open and the daemon is up, and show
the last reading, aged, between sessions. A CLI release that renames the payload fields stops the
statusline feed with only a stderr line. The factor drifts when Anthropic changes limits, and refitting
over a trailing window absorbs it. A second harness that bills differently needs its own decision
([ADR 4](0004-claude-code-is-the-one-harness-behind-a-seam.md)).
