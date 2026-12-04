import { defineConfig } from "@playwright/test";

const port = Number(process.env.CC_API_PORT ?? 7790);
const origin = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: "tests",
  workers: 1,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  timeout: 120_000,
  expect: { timeout: 90_000 },
  use: { baseURL: origin, browserName: "chromium", trace: "retain-on-failure" },
  webServer: {
    command: `just assets && go build -tags=demo -o .cc-demo ../../cmd/cc && exec ./.cc-demo demo --seed 3 --speed 0.5 --port ${port}`,
    url: `${origin}/api/rail`,
    timeout: 300_000,
    reuseExistingServer: false,
  },
});
