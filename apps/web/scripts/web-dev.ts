import { mkdtempSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { reapStale, recordPids } from "./web-dev-stale";

const root = new URL("../../..", import.meta.url).pathname;
for (const pid of reapStale(root)) console.log(`web-dev: stopped stale server pid ${pid} in ${root}`);

function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const srv = createServer();
    srv.once("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      const { port } = srv.address() as { port: number };
      srv.close(() => resolve(port));
    });
  });
}

const api = await freePort();
const web = await freePort();
writeFileSync(new URL("../.web-dev-url", import.meta.url), `http://127.0.0.1:${web}\n`);

const bin = join(mkdtempSync(join(tmpdir(), "cc-web-dev-")), "cc");
const build = Bun.spawnSync(["go", "build", "-tags=demo", "-o", bin, "./cmd/ccx"], {
  cwd: root,
  stdout: "inherit",
  stderr: "inherit",
});
if (!build.success) process.exit(1);

const demo = Bun.spawn([bin, "demo", "--seed", "1", "--warm", "8m", "--port", String(api)], {
  cwd: root,
  stdout: "inherit",
  stderr: "inherit",
});
const vite = Bun.spawn(["bunx", "vite", "--port", String(web), "--strictPort", "--host", "127.0.0.1"], {
  env: { ...process.env, CC_API_PORT: String(api) },
  stdout: "inherit",
  stderr: "inherit",
});

recordPids([demo.pid, vite.pid]);
console.log(`web-dev: http://127.0.0.1:${web} (demo api on ${api})`);

const stop = () => {
  demo.kill();
  vite.kill();
};
process.on("SIGINT", stop);
process.on("SIGTERM", stop);
await Promise.race([demo.exited, vite.exited]);
stop();
