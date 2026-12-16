import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import PlanRoute from "./page.tsx";
import type { PlanPage } from "@cc/wire/view.ts";

vi.mock("@solidjs/router", () => ({ useParams: () => ({ feature: "project:x" }) }));

const page: PlanPage = {
  feature: "project:x",
  version: 2,
  state: "proposed",
  spec_ref: "spec.md",
  planner: { name: "default", revision: 1, bound_by: "" },
  graph: { nodes: ["a", "b"], edges: [["a", "b"]] },
  tickets: [
    { key: "a", repo: "acme/alpha", title: "First", body: "do a", blocked_by: [] },
    { key: "b", repo: "acme/alpha", title: "Second", body: "do b", blocked_by: ["a"] },
  ],
  refusal: "",
  versions: [
    { version: 2, state: "proposed" },
    { version: 1, state: "discarded" },
  ],
  timeline: [],
  verbs: ["approve-plan", "request-plan-changes", "discard-plan"],
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("shows tickets, order, versions and the three verbs", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(page), { headers: { ETag: '"1"' } })));
  const { container } = render(() => <PlanRoute />);
  await new Promise((r) => setTimeout(r, 0));
  flush();

  expect(container.querySelector("[data-ticket=b]")?.textContent).toContain("blocked by a");
  expect(container.querySelector("[data-component=plan-graph]")?.textContent).toContain("a → b");
  expect(container.textContent).toContain("v1 · discarded");
  const buttons = [...container.querySelectorAll("button")].map((b) => b.textContent);
  expect(buttons).toEqual(["Approve", "Request changes", "Discard"]);
});
