import { memoryHistory } from "@solidjs/router";
import { render } from "@solidjs/testing-library";
import { flush } from "solid-js";
import { afterEach, beforeAll, expect, test, vi } from "vitest";
import { createApp } from "../../app.tsx";
import type { Candidate, LaunchModal, LaunchPicker } from "@cc/wire/view.ts";
import { interact } from "../../test/diagnostics.ts";

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute("open", "");
  };
});

afterEach(() => vi.unstubAllGlobals());

const candidate = (over: Partial<Candidate> & { url: string }): Candidate => ({
  ref: over.url,
  title: `title ${over.url}`,
  repo: "acme/alpha",
  feature: "x",
  label: "now",
  launchable: over.label !== "refused",
  reason: "",
  base: "origin/main",
  base_verdict: "",
  prompt_hash: `hash-${over.url}`,
  meta: "acme/alpha",
  blocked_by: [],
  initially_ticked: true,
  launch_blockers: [],
  dependents: [],
  workflow: { name: "v1", revision: 3, bound_by: "project" },
  ...over,
});

const modal = (over: Partial<LaunchModal> = {}): LaunchModal => ({
  feature: "x",
  title: "The x feature",
  sections: [
    { label: "now", title: "Launch now", hint: "No blockers." },
    { label: "on unlock", title: "Arm for later", hint: "Each launches when its blockers merge." },
  ],
  flight_title: "Already in flight or armed",
  project: { name: "acme" },
  feature_query: "x",
  ticket_query: "",
  pending: false,
  refused: "",
  launchable: true,
  empty: false,
  models: [
    { value: "opus", label: "Opus" },
    { value: "sonnet", label: "Sonnet" },
  ],
  default_model: "sonnet",
  efforts: [
    { value: "medium", label: "Medium" },
    { value: "high", label: "High" },
  ],
  workflows: ["default"],
  workflow: "default",
  launches: [
    {
      name: "v1",
      revision: 3,
      bound_by: "project",
      steps: [
        { step: "implement", model: "sonnet", effort: "medium", model_fixed: false, effort_fixed: false },
        { step: "review", model: "opus", effort: "medium", model_fixed: true, effort_fixed: false },
      ],
    },
  ],
  candidates: [
    candidate({ url: "a", dependents: ["b"] }),
    candidate({ url: "b", label: "on unlock", blocked_by: ["a"], launch_blockers: ["a"] }),
    candidate({ url: "c", label: "refused", reason: "base conflicted", initially_ticked: false }),
  ],
  ...over,
});

function serve(routes: Record<string, unknown>) {
  const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
    if (url === "/api/launch/preview") return Response.json({ summary: "Launches 1 now, arms 1 for later", button: "Launch 1 now · arm 1", slots: { label: "Slots", pct: 25, value: "1 of 4 slots in use", note: "", warn: false }, usage: { label: "Five-hour", pct: 62, value: "62%", note: "Resets in 1h 48m", warn: false }, warn: "", picks: [{ url: "b", word: "Refused", refusal: "base conflicted" }], then: [{ label: "When a merges", value: "b launches" }] });
    if (init?.method === "POST") return new Response(null, { status: 204 });
    const body = url === "/api/keymap" ? [] : routes[url];
    return body === undefined ? new Response(null, { status: 404 }) : Response.json(body);
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

async function mount(path: string) {
  const history = memoryHistory(path);
  const App = createApp(history);
  const view = render(() => <App />);
  await vi.waitFor(() => expect(view.container.querySelector("#launch-dialog-title")).not.toBeNull());
  return view.container;
}

test("a feature launch ticks what can launch, refuses a blocked tick, and posts the ticked tickets", async () => {
  const fetchMock = serve({ "/api/launch/candidates?feature=x": modal() });
  const container = await mount("/f/x/launch");
  const boxes = [...container.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')];
  expect(boxes.map((b) => b.checked)).toEqual([true, true]);
  await vi.waitFor(() =>
    expect(container.querySelector("[aria-labelledby=launch-dialog-title] kbd")?.closest("button")?.textContent).toContain(
      "Launch 1 now · arm 1",
    ),
  );
  expect(container.querySelector("[data-launch-summary]")?.textContent).toBe("Launches 1 now, arms 1 for later");
  expect(container.querySelector("details summary")?.textContent).toContain("Already in flight or armed");
  expect(container.querySelector("#launch-dialog-title")?.textContent).toBe("Launch The x feature");
  expect(container.querySelector("[data-launch-pin]")?.textContent).toBe("v1 r3 (project)");
  const editable = [...container.querySelectorAll("[data-launch-step]")].map((row) =>
    [...row.querySelectorAll("button")].map((b) => b.getAttribute("aria-label")),
  );
  expect(editable).toEqual([["v1 implement model", "v1 implement effort"], ["v1 review effort"]]);
  const panel = container.querySelector("[data-launch-preview]")?.textContent ?? "";
  expect(panel).toContain("1 of 4 slots in use");
  expect(panel).toContain("Resets in 1h 48m");
  expect(panel).toContain("When a merges");
  expect(panel).toContain("base conflicted");

  await interact("clear the blocker while its dependant is ticked", async () => {
    boxes[0]?.click();
    flush();
  });
  expect([...container.querySelectorAll("[role='alert']")].map((alert) => alert.textContent).join(" ")).toContain("depends on a");
  expect(boxes[0]?.checked).toBe(true);

  await interact("clear the dependant, then the blocker", async () => {
    boxes[1]?.click();
    flush();
    boxes[0]?.click();
    flush();
  });
  expect(container.querySelector("[aria-labelledby=launch-dialog-title] kbd")?.closest("button")?.disabled).toBe(true);

  await interact("tick both again", async () => {
    boxes[0]?.click();
    flush();
  });
  fetchMock.mockClear();
  container.querySelector("[aria-labelledby=launch-dialog-title] kbd")?.closest("button")?.click();
  await vi.waitFor(() => expect(fetchMock).toHaveBeenCalled());
  const [url, init] = fetchMock.mock.calls[0] ?? [];
  expect(url).toBe("/api/launch");
  const body = init?.body as URLSearchParams;
  expect(body.getAll("ticket")).toEqual(["a"]);
  expect(body.getAll("hash")).toEqual(["a hash-a"]);
  expect(body.getAll("factory")).toEqual(["a v1 3"]);
  expect(body.getAll("choice")).toEqual(["v1 sonnet medium implement", "v1 opus medium review"]);
});

test("an import in flight, a refused import and an empty feature each say so", async () => {
  serve({ "/api/launch/candidates?feature=x": modal({ pending: true, candidates: [] }) });
  expect((await mount("/f/x/launch")).textContent).toContain("importing x");

  serve({ "/api/launch/candidates?feature=x": modal({ refused: "no such milestone", candidates: [] }) });
  expect((await mount("/f/x/launch")).textContent).toContain("import of x refused: no such milestone");

  serve({ "/api/launch/candidates?feature=x": modal({ empty: true, candidates: [] }) });
  expect((await mount("/f/x/launch")).textContent).toContain("x has no tickets to launch.");
});

test("a ticket slice loads its candidates by ticket", async () => {
  const fetchMock = serve({ "/api/launch/candidates?ticket=a": modal({ feature: "", title: "" }) });
  const container = await mount("/launch?ticket=a");
  expect(fetchMock.mock.calls.map((call) => call[0])).toContain("/api/launch/candidates?ticket=a");
  expect(container.querySelector("#launch-dialog-title")?.textContent).toBe("Launch tickets");
});

test("the picker lists features with their counts", async () => {
  const picker: LaunchPicker = {
    features: [{ name: "x", project: { name: "acme" }, path: "/f/x/launch", now: 2, on_unlock: 1 }],
  } as LaunchPicker;
  serve({ "/api/launch": picker });
  const container = await mount("/launch");
  const pick = () => container.querySelector('[aria-label="features with launchable work"] a');
  await vi.waitFor(() => expect(pick()).not.toBeNull());
  expect(pick()?.getAttribute("href")).toBe("/f/x/launch");
  expect(pick()?.querySelector("span:last-of-type")?.textContent).toBe("2 ready · 1 on unlock");
});
