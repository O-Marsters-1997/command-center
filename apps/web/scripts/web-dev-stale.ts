import { existsSync, readFileSync, realpathSync, writeFileSync } from "node:fs";
import { resolve, sep } from "node:path";

export const pidFile = new URL("../.web-dev-pids", import.meta.url).pathname;

function cwdOf(pid: number): string | undefined {
  const out = Bun.spawnSync(["lsof", "-a", "-p", String(pid), "-d", "cwd", "-Fn"]).stdout.toString();
  return out.split("\n").find((l) => l.startsWith("n"))?.slice(1);
}

function startOf(pid: number): string {
  return Bun.spawnSync(["ps", "-o", "lstart=", "-p", String(pid)]).stdout.toString().trim();
}

export function recordPids(pids: number[], file = pidFile): void {
  writeFileSync(file, pids.map((pid) => `${pid}\t${startOf(pid)}`).join("\n") + "\n");
}

/** Stops processes a previous run recorded, only when still the same process with its working directory inside root. */
export function reapStale(root: string, file = pidFile): number[] {
  if (!existsSync(file)) return [];
  const base = realpathSync(resolve(root));
  const reaped: number[] = [];
  for (const line of readFileSync(file, "utf8").split("\n")) {
    const [id, started] = line.split("\t");
    const pid = Number(id);
    if (!pid || !started || startOf(pid) !== started) continue;
    const cwd = cwdOf(pid);
    if (cwd !== base && !cwd?.startsWith(base + sep)) continue;
    try {
      process.kill(pid, "SIGTERM");
      reaped.push(pid);
    } catch {
      continue;
    }
  }
  return reaped;
}
