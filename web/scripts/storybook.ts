import { writeFileSync } from "node:fs";
import { createServer } from "node:net";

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

const port = await freePort();
writeFileSync(new URL("../.storybook-url", import.meta.url), `http://127.0.0.1:${port}\n`);

const storybook = Bun.spawn(
  ["bunx", "storybook", "dev", "--port", String(port), "--host", "127.0.0.1", "--no-open", "--ci"],
  { stdout: "inherit", stderr: "inherit" },
);
process.on("SIGINT", () => storybook.kill());
process.on("SIGTERM", () => storybook.kill());
process.exit(await storybook.exited);
