import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { resolve, sep } from "node:path";

export const pidFile = new URL("../.web-dev-pids", import.meta.url).pathname;

function cwdOf(pid: number): string | undefined {
  const out = Bun.spawnSync(["lsof", "-a", "-p", String(pid), "-d", "cwd", "-Fn"]).stdout.toString();
  return out.split("\n").find((l) => l.startsWith("n"))?.slice(1);
}

export function recordPids(pids: number[], file = pidFile): void {
  writeFileSync(file, pids.join("\n") + "\n");
}

/** Stops processes a previous run recorded, only when their working directory is inside root. */
export function reapStale(root: string, file = pidFile): number[] {
  if (!existsSync(file)) return [];
  const base = resolve(root);
  const reaped: number[] = [];
  for (const pid of readFileSync(file, "utf8").split("\n").map(Number)) {
    if (!pid) continue;
    const cwd = cwdOf(pid);
    if (cwd !== base && !cwd?.startsWith(base + sep)) continue;
    process.kill(pid, "SIGTERM");
    reaped.push(pid);
  }
  return reaped;
}
