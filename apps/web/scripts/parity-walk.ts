import { existsSync, mkdtempSync, readFileSync, realpathSync, rmSync, symlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { reapStale } from "./web-dev-stale";

const { values, positionals } = parseArgs({
  args: Bun.argv.slice(2),
  options: { pair: { type: "string", default: "session" } },
  allowPositionals: true,
});
const base = positionals[0];
if (!base) {
  console.error("usage: parity-walk <base> [--pair <id>]");
  process.exit(2);
}
const pair = values.pair as string;
const repo = new URL("../../..", import.meta.url).pathname;
const scratch = mkdtempSync(join(tmpdir(), "cc-parity-walk-"));

function run(cmd: string[], cwd: string): string {
  const p = Bun.spawnSync(cmd, { cwd, stdout: "pipe", stderr: "inherit" });
  if (!p.success) throw new Error(`${cmd.join(" ")} exited ${p.exitCode}`);
  return p.stdout.toString().trim();
}

async function ready(dir: string): Promise<void> {
  const file = join(dir, "apps/web/.web-dev-url");
  for (let i = 0; i < 180; i++) {
    if (existsSync(file)) {
      const ok = await fetch(readFileSync(file, "utf8").trim()).then((r) => r.ok, () => false);
      if (ok) return;
    }
    await Bun.sleep(1000);
  }
  throw new Error(`no app answering in ${dir}`);
}

interface Baseline {
  lines_before: number;
  lines_after: number;
  verdict: string;
}

async function measure(sha: string, previous: string | undefined, next: string): Promise<Baseline | undefined> {
  const dir = join(scratch, sha.slice(0, 12));
  run(["git", "worktree", "add", "--detach", dir, sha], repo);
  let app: ReturnType<typeof Bun.spawn> | undefined;
  try {
    symlinkSync(realpathSync(join(repo, "design/prototype")), join(dir, "design/prototype"));
    run(["bun", "install", "--frozen-lockfile"], dir);
    app = Bun.spawn(["bun", "scripts/web-dev.ts"], {
      cwd: join(dir, "apps/web"),
      stdout: "ignore",
      stderr: "ignore",
    });
    await ready(dir);
    const args = ["parity", "check", "--root", dir, "--pair", pair, "--summary", "--json", "--write-baseline", next];
    if (previous) args.push("--baseline", previous);
    const out = Bun.spawnSync(args, { cwd: dir, stdout: "pipe", stderr: "inherit" }).stdout.toString();
    const baseline = JSON.parse(out).pairs?.[0]?.baseline;
    if (previous && !baseline) throw new Error(`parity gave no baseline verdict for ${sha}`);
    return baseline;
  } finally {
    app?.kill();
    await app?.exited;
    reapStale(dir, join(dir, "apps/web/.web-dev-pids"));
    Bun.spawnSync(["git", "worktree", "remove", "--force", dir], { cwd: repo });
  }
}

try {
  const commits = run(["git", "rev-list", "--first-parent", "--reverse", `${base}..HEAD`], repo).split("\n").filter(Boolean);
  let previous = join(scratch, "base.json");
  await measure(run(["git", "rev-parse", base], repo), undefined, previous);
  console.log("| commit | subject | lines before | lines after | verdict |");
  console.log("| --- | --- | --- | --- | --- |");
  for (const sha of commits) {
    const next = join(scratch, `${sha}.json`);
    const b = await measure(sha, previous, next);
    const subject = run(["git", "log", "-1", "--format=%s", sha], repo).replaceAll("|", "\\|");
    console.log(`| ${sha.slice(0, 8)} | ${subject} | ${b?.lines_before} | ${b?.lines_after} | ${b?.verdict} |`);
    previous = next;
  }
} finally {
  rmSync(scratch, { recursive: true, force: true });
}
