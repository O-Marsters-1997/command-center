import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";

afterEach(() => vi.unstubAllGlobals());

const tile = (Metric: string, label: string, figure: string, current = false) => ({
  current,
  Metric,
  label,
  figure,
  chip: "↗ +4.0%",
  path: `/insights?metric=${Metric}`,
  spark: "M 0 20 L 72 4",
  Change: { Fraction: 0.04, Tone: "good" },
});

const page = {
  params: { range: "30d", view: "ticket", repo: "", feature: "" },
  scope: "3 merged tickets in the last 30 days",
  repos: [{ label: "alpha", current: false }],
  features: [],
  ranges: [{ label: "30d", path: "/insights", current: true }],
  views: [
    { label: "Each ticket", path: "/insights", current: true },
    { label: "By week", path: "/insights?view=week", current: false },
  ],
  tiles: [tile("tokens", "Tokens", "1.2k", true), tile("wall", "Wall clock", "1h 00m")],
  merged: [
    {
      ticket: "#7",
      title: "Fix it",
      href: "/s/o/r/7",
      feature: "feat-a",
      merged_at: "2026-01-01T00:00:00Z",
      spend: { pct: "~8.2%", usd: "$4.12", estimated: true, calibrating: false },
      tokens: "1.5k",
      wall: "2h 00m",
      pushes: 2,
    },
  ],
  cost: { Selected: "tokens", Dots: [{}] },
  limits: [
    { label: "5h", pct: 0, no_reading: true, stale: false, resets_in: "", read_ago: "" },
    { label: "7d", pct: 42, no_reading: false, stale: false, resets_in: "in 2h 00m", resets_at: "2026-01-01T00:00:00Z" },
  ],
  chart_src: "/api/insights/chart?view=ticket",
  spend_src: "/api/insights/spend",
  copy: {
    cost: { title: "Cost over time", note: "Spend across every run.", empty: "No runs in this range." },
    per_ticket: { title: "Per merged ticket", note: "Each dot is one ticket.", empty: "None." },
    rework: { title: "Rework", note: "Pushes needed.", empty: "None." },
    stages: { title: "Where tokens go", note: "By stage.", empty: "None." },
    parks: { title: "Why runs parked", note: "Reasons.", empty: "No runs parked in this range." },
    workflows: { title: "Workflow steps by revision", note: "Per step.", empty: "No workflow runs in this range." },
    jobs: { title: "Failing jobs", note: "CI checks.", empty: "No CI job failed in this range." },
    hotspots: { title: "Conflict hotspots", note: "Paths.", empty: "No merge conflicts in this range." },
    pairs: { title: "Should have been stacked", note: "Pairs.", empty: "No conflicting pairs in this range." },
    limits_note: "Launching pauses when the five-hour limit is spent.",
  },
  kpis: [
    { label: "Tokens spent", value: "30.0k", sub: "20.0k in the prior 30 days" },
    { label: "Merged tickets", value: "3", sub: "2 in the prior 30 days" },
  ],
  rework: { Selected: "green", Weeks: [] },
  rework_src: "/api/insights/rework",
  rework_view: [],
  hotspots: [],
  pairs: [],
  parks: [],
  workflows: [
    {
      workflow: "default",
      revision: 2,
      step: "build",
      runs: 4,
      pass_rate: "75%",
      mean_rounds: "1.5",
      mean_duration: "2m0s",
      spend: { pct: "6.0%", usd: "$3.00", estimated: false, calibrating: false },
      park_rate: "25%",
    },
  ],
  jobs: [],
  breakdown: {
    stages: [{ label: "Building", time: "50m", width: "100.00" }],
    steps: [
      {
        step: "implement",
        runs: 2,
        time: "35m",
        width: "70.00",
        spend: { pct: "5.0%", usd: "$2.50", estimated: false, calibrating: false },
      },
    ],
    between_steps: "15m",
    total: "50m",
    note: "1 merged ticket has no stage history and is left out.",
  },
  bands: [],
  empty: null,
};

const chart = {
  unit: "tokens",
  view: "ticket",
  dots: [
    { ticket: "#7", title: "t", href: "/s/o/r/7", merged_at: "2026-01-01T00:00:00Z", value: 10, rolling: 10 },
  ],
  buckets: [],
  range_median: 10,
};

const spend = { unit: "usd", days: [{ start: "2026-01-01T00:00:00Z", usd: 1.5 }, { start: "2026-01-02T00:00:00Z", usd: 2 }] };

test("the insights page renders its sections, limits and chart from the view model", async () => {
  vi.stubGlobal("fetch", async (url: string) =>
    Response.json(
      url.startsWith("/api/insights/chart")
        ? chart
        : url.startsWith("/api/insights/spend")
          ? spend
          : url.startsWith("/api/insights")
            ? page
            : [],
    ),
  );
  const App = createApp(memoryHistory("/insights"));
  const { container } = render(() => <App />);

  await vi.waitFor(() => expect(container.querySelector("#limits-h")).not.toBeNull(), { timeout: 8000 });
  await vi.waitFor(() => expect(container.querySelector(".ts-chart-host svg")).not.toBeNull(), {
    timeout: 8000,
  });

  const limits = container.querySelector('ul[aria-label="limits"]')?.textContent ?? "";
  expect(limits).toContain("No reading · reset unknown");
  expect(limits).toContain("42%");
  expect(container.querySelector('section[aria-labelledby="week-h"]')?.textContent).toContain("Spend across every run.");
  expect(container.querySelector('section[aria-labelledby="parks-h"]')?.textContent).toContain(
    "No runs parked in this range.",
  );
  expect(container.querySelector('section[aria-labelledby="workflows-h"]')?.textContent).toContain("default r2");
  expect(container.querySelector('[aria-label="Daily spend"]')).not.toBeNull();
  expect(container.querySelector('[aria-label="Metric"] [data-pressed]')?.textContent).toBe("Tokens");
  expect(container.querySelector('section[aria-labelledby="cost-h"]')?.textContent).toContain("1.2k");
  expect(container.querySelector('[aria-label="Grouping"] [data-pressed]')?.textContent).toBe("Each ticket");
  expect(container.querySelector('[aria-label="Range"] [data-pressed]')?.textContent).toBe("30d");
  const merged = container.querySelector('[data-part="ins-tk"]');
  expect(merged?.getAttribute("href")).toBe("/s/o/r/7");
  expect(merged?.textContent).toContain("Fix it");
  expect(merged?.closest("tr")?.textContent).toContain("~8.2%$4.12");
  const kpis = container.querySelector('[data-component="kpi-strip"]')?.textContent ?? "";
  expect(kpis).toContain("30.0k");
  expect(kpis).toContain("2 in the prior 30 days");
  const breakdown = container.querySelector('section[aria-labelledby="stage-share-h"]');
  expect(breakdown?.querySelector("ul[aria-label='time by stage']")?.textContent).toContain("Building50m");
  expect(breakdown?.querySelector("ul[aria-label='time by step']")?.textContent).toMatch(
    /implement35m .*\$2\.50.*2 runs/,
  );
  expect(breakdown?.textContent).toContain("1 merged ticket has no stage history");
}, 30_000);
