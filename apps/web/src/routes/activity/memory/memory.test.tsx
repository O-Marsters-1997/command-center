import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, expect, test, vi } from "vitest";
import { createApp } from "../../../app.tsx";
import { settleMs } from "./memory-chart-logic.ts";
import type { MemoryChart } from "@cc/wire/view.ts";
import { interact } from "../../../test/diagnostics.ts";
import { emptyRail } from "../../../test/rail-fixture.ts";

const bar = (hour: number, extra: Partial<MemoryChart["bars"][number]> = {}) => ({
  start: `2026-08-20T${String(hour).padStart(2, "0")}:00:00Z`,
  end: `2026-08-20T${String(hour + 1).padStart(2, "0")}:00:00Z`,
  pct: 40,
  title: `bar ${hour}`,
  spike: false,
  path: `/activity?at=${hour}`,
  selected: false,
  ...extra,
});

const chart = (over: Partial<MemoryChart> = {}): MemoryChart => ({
  presets: [
    { label: "1h", path: "/activity?from=1", current: false },
    { label: "24h", path: "/activity?from=2", current: true },
  ],
  bars: [bar(10), bar(11), bar(12, { selected: true, spike: true, pct: 94 })],
  ticks: [{ left: 33.333, label: "11:00" }],
  threshold: 90,
  caption: {
    label: "Thu 12:00–13:00",
    gb: "15.0 GB",
    spike: true,
    culprit: { Name: "gopls", RSS: 3, Runs: 3 },
    breakdown: {
      runs: [{ ref: "cc#1", title: "Fix", gb: "1.0 GB", procs: [{ args: "gopls serve", gb: "1.0 GB" }] }],
      other_gb: "12.0 GB",
    },
  },
  read_error: "",
  title: "Memory",
  note: "Peak memory on this machine.",
  limit_label: "90% of 32 GB",
  prev_path: "/activity?at=11",
  next_path: "",
  pan_prev_path: "/activity?pan=prev",
  pan_next_path: "",
  zoom_in_path: "/activity?zoom=in",
  zoom_out_path: null,
  ...over,
});

let body: MemoryChart;
const tray = { glyph: "done", in_progress: [], recent: [] };
const activity = {
  tray,
  params: { query: "", outcome: "", verb: "", project: "", feature: "", range: "", page: 1 },
  days: [],
  tabs: [],
  sub: "",
  search_placeholder: "",
  ranges: [],
  older_note: "",
  progress: { title: "In progress", count: 0, empty: "" },
  verbs: [],
  features: [],
  projects: [],
  clear_path: "/activity",
  read_error: "",
};
const serve = async (url: string) => {
  if (url.startsWith("/api/memory")) return Response.json(body);
  if (url.startsWith("/api/rail")) return Response.json(emptyRail);
  if (url.startsWith("/api/keymap")) return Response.json([]);
  if (url.startsWith("/api/activity/tray")) return Response.json(tray);
  if (url.startsWith("/api/activity")) return Response.json(activity);
  return Response.json([]);
};
const fetchMock = vi.fn(serve);

afterEach(() => {
  vi.unstubAllGlobals();
  fetchMock.mockReset();
  fetchMock.mockImplementation(serve);
});

async function mount(history = memoryHistory("/activity")) {
  vi.stubGlobal("fetch", fetchMock);
  const App = createApp(history);
  const view = render(() => <App />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  return { ...view, history };
}

test("the chart reads the memory view model and models its caption, breakdown and disabled controls", async () => {
  body = chart();
  const { container } = await mount();

  expect(fetchMock.mock.calls.map((c) => c[0])).toContain("/api/memory");
  const bars = [...container.querySelectorAll<HTMLAnchorElement>("a[data-bar]")];
  expect(bars.map((b) => b.getAttribute("aria-label"))).toEqual(["bar 10", "bar 11", "bar 12"]);
  expect(bars.map((b) => b.getAttribute("aria-current"))).toEqual([null, null, "true"]);
  expect(container.querySelector("p[aria-live]")?.textContent).toContain("15.0 GB");
  expect(container.querySelector("p[aria-live]")?.textContent).toContain("Mostly gopls across 3 runs.");
  expect(container.querySelector("#mem details")?.hasAttribute("open")).toBe(false);
  expect(container.querySelector("#mem details")?.textContent).toContain("Everything else on the machine");
  expect(container.querySelector('span[aria-disabled="true"][aria-label="Zoom out"]')).not.toBeNull();
  expect(container.querySelector('span[aria-disabled="true"][aria-label="Next bucket"]')).not.toBeNull();
  expect(container.querySelector<HTMLAnchorElement>('a[aria-label="Zoom in"]')?.getAttribute("href")).toBe(
    "/activity?zoom=in",
  );
  expect(container.querySelector('nav[aria-label="Time range"] a[aria-current="true"]')?.textContent).toBe("24h");
});

test("a bucket with no samples says so, and a read error shows an alert", async () => {
  body = chart({
    caption: { label: "Thu 12:00–13:00", gb: "", spike: false, culprit: null, breakdown: null },
    read_error: "Could not load memory: boom",
  });
  const { container } = await mount();

  expect(container.querySelector("p[aria-live]")?.textContent).toContain("No samples.");
  expect(container.querySelector("#mem details")).toBeNull();
  expect(container.querySelector("#mem [role=alert]")?.textContent).toBe("Could not load memory: boom");
});

test("a failed fetch shows an alert instead of the chart", async () => {
  fetchMock.mockImplementation(async (url: string) =>
    url.startsWith("/api/memory") ? new Response(null, { status: 500 }) : serve(url),
  );
  const { container } = await mount();

  expect(container.querySelector("#mem [role=alert]")?.textContent).toContain("Memory failed to load: ");
  expect(container.querySelector("a[data-bar]")).toBeNull();
});

test("arrow keys move the selection at once and navigate once after the settle delay", async () => {
  body = chart({ bars: [bar(10), bar(11, { selected: true }), bar(12)] });
  const { container, history } = await mount();
  const current = () =>
    [...container.querySelectorAll("a[data-bar]")].map((b) => b.getAttribute("aria-current") === "true");

  await interact("press ArrowRight", async () => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true, cancelable: true }));
    flush();
  });
  expect(current()).toEqual([false, false, true]);
  expect(history.get()).toBe("/activity");

  await new Promise((r) => setTimeout(r, settleMs + 50));
  expect(history.get()).toBe("/activity?at=12");
});

test("an arrow past the first bar pans, and past the last bar of a live window does nothing", async () => {
  body = chart({ bars: [bar(10, { selected: true }), bar(11), bar(12)] });
  const { history } = await mount();

  await interact("press ArrowLeft on the first bar", async () => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowLeft", bubbles: true, cancelable: true }));
  });
  await new Promise((r) => setTimeout(r, settleMs + 50));
  expect(history.get()).toBe("/activity?pan=prev");
});

test("an arrow past the last bar with no pan path stays put", async () => {
  body = chart();
  const { history } = await mount();

  await interact("press ArrowRight on the last bar", async () => {
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true, cancelable: true }));
  });
  await new Promise((r) => setTimeout(r, settleMs + 50));
  expect(history.get()).toBe("/activity");
});

const pointer = (type: string, target: Element, pointerType = "mouse") => {
  const e = new MouseEvent(type, { bubbles: true, button: 0 });
  Object.defineProperty(e, "pointerType", { value: pointerType });
  target.dispatchEvent(e);
};

test("dragging across bars navigates to the brushed span", async () => {
  body = chart({ bars: [bar(10), bar(11), bar(12), bar(13)] });
  const { container, history } = await mount();
  const bars = container.querySelectorAll("a[data-bar]");

  await interact("brush bars 0 to 2", async () => {
    pointer("pointerdown", bars[0]!);
    pointer("pointerup", bars[2]!);
  });
  await new Promise((r) => setTimeout(r, 0));
  const url = new URL(history.get(), "http://x");
  expect(url.pathname).toBe("/activity");
  expect(url.searchParams.get("from")).toBe("1787220000");
  expect(url.searchParams.get("to")).toBe("1787230800");
  expect(url.searchParams.get("at")).toBe("1787230799");
});

test("a touch drag, a drag within one bar and a drag over the whole window do not navigate", async () => {
  body = chart({ bars: [bar(10), bar(11), bar(12)] });
  const { container, history } = await mount();
  const bars = container.querySelectorAll("a[data-bar]");

  await interact("touch drag", async () => {
    pointer("pointerdown", bars[0]!, "touch");
    pointer("pointerup", bars[2]!, "touch");
  });
  await interact("drag within one bar", async () => {
    pointer("pointerdown", bars[1]!);
    pointer("pointerup", bars[1]!);
  });
  await interact("drag over the whole window", async () => {
    pointer("pointerdown", bars[2]!);
    pointer("pointerup", bars[0]!);
  });
  expect(history.get()).toBe("/activity");
});

test("arrow keys typed in a field do not move the selection", async () => {
  body = chart({ bars: [bar(10), bar(11, { selected: true }), bar(12)] });
  const { container, history } = await mount();
  const input = document.createElement("input");
  document.body.append(input);

  await interact("press ArrowRight in an input", async () => {
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true, cancelable: true }));
  });
  await new Promise((r) => setTimeout(r, settleMs + 50));
  input.remove();
  expect(history.get()).toBe("/activity");
  expect(container.querySelector("a[data-bar][aria-current=true]")?.getAttribute("data-bar")).toBe("1");
});
