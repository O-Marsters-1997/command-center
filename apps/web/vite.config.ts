import { execFile } from "node:child_process";
import { fileURLToPath } from "node:url";
import { loadEnv, type Plugin } from "vite";
import { defineConfig } from "vitest/config";
import solid from "@solidjs/vite-plugin";
import tailwindcss from "@tailwindcss/vite";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));

function prototypeViews(): Plugin {
  return {
    name: "cc-prototype-views",
    apply: "serve",
    configureServer(server) {
      server.middlewares.use("/__prototype-views", (_req, res) => {
        execFile("bun", ["design/fixtures/views.ts"], { cwd: repoRoot, maxBuffer: 64 << 20 }, (err, stdout, stderr) => {
          res.setHeader("content-type", err ? "text/plain" : "application/json");
          res.statusCode = err ? 500 : 200;
          res.end(err ? `bun design/fixtures/views.ts failed (is design/prototype linked? just prototype-link)\n${stderr}` : stdout);
        });
      });
    },
  };
}

export default defineConfig(({ command, mode }) => {
  const api = `http://127.0.0.1:${loadEnv(mode, ".", "CC_").CC_API_PORT ?? 7777}`;
  return {
    base: command === "build" ? "/assets/" : "/",
    plugins: [tailwindcss(), solid(), prototypeViews()],
    define: command === "build" ? { "process.env.NODE_ENV": JSON.stringify(mode) } : {},
    server: {
      proxy: {
        "/api": api,
        "/stream": api,
        "/assets": {
          target: api,
          bypass: (req) => (req.url?.startsWith("/assets/fonts/") ? req.url.slice("/assets".length) : undefined),
        },
      },
    },
    build: {
      outDir: "dist",
      lib: {
        entry: { app: "src/main.tsx" },
        formats: ["es"],
        fileName: (_format, entryName) => `${entryName}.js`,
        cssFileName: "app",
      },
    },
    test: {
      projects: [
        {
          extends: true,
          test: {
            name: "unit",
            environment: "jsdom",
            include: ["src/**/*.test.tsx"],
            setupFiles: ["src/test/setup.ts"],
            server: { deps: { inline: [/@kobalte\/|@solid-primitives\//] } },
          },
        },
      ],
    },
  };
});
