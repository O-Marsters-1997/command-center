import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import { playwright } from "@vitest/browser-playwright";
import { loadEnv } from "vite";
import { defineConfig } from "vitest/config";
import solid from "@solidjs/vite-plugin";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ command, mode }) => {
  const api = `http://127.0.0.1:${loadEnv(mode, ".", "CC_").CC_API_PORT ?? 7777}`;
  return {
    base: command === "build" ? "/assets/dist/" : "/",
    plugins: [tailwindcss(), solid()],
    define: command === "build" ? { "process.env.NODE_ENV": JSON.stringify(mode) } : {},
    server: {
      proxy: {
        "/api": api,
        "/stream": api,
        "/graph.json": api,
        "/assets": api,
        "^(/s/[^/]+/[^/]+/[^/]+)?/insights/(chart|rework)(\\?.*)?$": api,
        "^/(projects(/[^/]+(/delete)?)?|repos/[^/]+/[^/]+/project)$": {
          target: api,
          bypass: (req) => (req.method === "POST" ? undefined : req.url),
        },
        "/ticket": {
          target: api,
          bypass: (req) => (req.headers.accept?.includes("text/event-stream") ? undefined : req.url),
        },
      },
    },
    build: {
      outDir: "../internal/web/assets/dist",
      emptyOutDir: false,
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
            include: ["tests/**/*.test.tsx"],
            setupFiles: ["tests/setup.ts"],
          },
        },
        {
          extends: true,
          plugins: [storybookTest({ configDir: ".storybook" })],
          test: {
            name: "storybook",
            browser: { enabled: true, provider: playwright(), instances: [{ browser: "chromium" }] },
          },
        },
      ],
    },
  };
});
