# 5. Repos are tracked, and each carries its own settings

**Date:** 2026-10-08 · **Status:** accepted

## Context

The daemon's config describes the daemon: where its data lives, how it starts an agent and how many
run at once. Which repos it drives, and the rules an agent works under in each, belong to the operator
and to each repo's owners. A per-repo setting held in the daemon's config would change what agents may
touch without review by anyone who owns the repo.

## Decision

- **A repo is tracked**: a row in `repos` named `owner/name` with its remote, added from the Repos
  page. Command Centre clones it to `<data_dir>/repos/<owner>/<name>`. It never resets, pulls or
  checks out a checkout: it clones or seeds by copy if absent, fetches if `origin` matches, and
  refuses otherwise. The Track form takes an optional local path whose `origin` matches; it is copied
  with `git clone --local` and `origin` repointed, so the operator's working tree is never adopted.
- **The daemon config** is `<data dir>/config.toml`
  ([ADR 20](0020-one-ccx-binary-and-the-cli-is-the-contract.md)). `CC_AGENT_COMMAND` is a JSON array,
  since a shell split could silently mis-split it.
- **A repo's settings live in `.command-centre.toml`** at its root, read from `origin/main`, never
  from a ticket's branch or worktree. The observer reads them after its fetch, and `derive.RulesFor`
  builds `Rules` from them, so the loop and every view derive with the same settings and a change on
  `origin/main` takes effect next tick.
- A missing file means defaults. A parse error, an unknown key or an invalid value is a read error:
  it becomes the tick's last error and the repo is skipped for every act step that tick.

## Consequences

One config runs on a laptop and a fresh host. Tightening a repo's guardrails is a pull request to that
repo, and so is loosening one. The settings file is always denied to agent pushes
([ADR 14](0014-protected-paths-push-and-are-shown-loudly.md)), so only a human can merge it. Every
tracked repo must be squash-merge only; startup refuses one that allows merge commits or rebase
merges, because GitHub's PR state is the only merge test.
