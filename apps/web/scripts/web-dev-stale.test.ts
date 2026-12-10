import { expect, test } from "bun:test";
import { mkdtempSync, realpathSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { reapStale, recordPids } from "./web-dev-stale";

const dir = () => realpathSync(mkdtempSync(join(tmpdir(), "web-dev-stale-")));

test("stops a recorded process in this worktree and leaves another worktree's alone", async () => {
  const mine = dir();
  const theirs = dir();
  const stale = Bun.spawn(["sleep", "60"], { cwd: mine });
  const other = Bun.spawn(["sleep", "60"], { cwd: theirs });
  const file = join(mine, "pids");
  recordPids([stale.pid, other.pid], file);
  try {
    expect(reapStale(mine, file)).toEqual([stale.pid]);
    await stale.exited;
    expect(other.exitCode).toBeNull();
  } finally {
    other.kill();
  }
});
