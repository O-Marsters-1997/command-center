import { defineConfig } from "@playwright/test";

const port = Number(process.env.CC_API_PORT ?? 7790);

export default defineConfig({
  testDir: "journeys",
  workers: 1,
  reporter: "list",
  timeout: 120_000,
  expect: { timeout: 90_000 },
  use: { baseURL: `http://127.0.0.1:${port}`, browserName: "chromium" },
  webServer: {
    command: `bun run build && go build -tags=demo -o .cc-demo ../../cmd/cc && exec ./.cc-demo demo --seed 3 --speed 0.5 --port ${port}`,
    url: `http://127.0.0.1:${port}/api/rail`,
    timeout: 300_000,
    reuseExistingServer: false,
  },
});
