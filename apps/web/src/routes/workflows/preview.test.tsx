import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import WorkflowPreviewPage from "./preview.tsx";
import type { WorkflowPreview, WorkflowStepView } from "@cc/wire/view.ts";

vi.mock("@solidjs/router", () => ({ useParams: () => ({ token: "abc" }) }));

const check: WorkflowStepView = {
  name: "check",
  command: "verify",
  model: "",
  effort: "",
  tools: [],
  prompt: "",
  resumes: false,
  judges: "commit",
  routes: [
    { verdict: "passed", to: "done", commits: false },
    { verdict: "failed", to: "fix", commits: true },
  ],
};

const redCI: WorkflowStepView = {
  ...check,
  name: "redCI",
  command: "",
  model: "sonnet",
  effort: "high",
  judges: "",
  routes: [{ verdict: "fixed", to: "done", commits: true }],
};

const page: WorkflowPreview = {
  name: "v2",
  revision: 2,
  max_fix_rounds: 2,
  steps: [check],
  events: [
    { name: "redCI", carries_on: "", step: redCI },
    { name: "messages", carries_on: "check", step: null },
  ],
  diff: "  maxFixRounds: 2\n+ event messages -> check",
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function show(view: WorkflowPreview) {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(view), { headers: { ETag: '"1"' } })));
  const { container } = render(() => <WorkflowPreviewPage />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  return container;
}

test("shows steps, routes, rules, events and the diff", async () => {
  const container = await show(page);

  const step = container.querySelector("[data-step=check]");
  expect(step?.textContent).toContain("verify · judges commit");
  expect(step?.querySelector("[data-verdict=passed]")?.textContent).toBe("passed → done");
  expect(step?.querySelector("[data-verdict=failed]")?.textContent).toBe("failed → fix · commits");
  const event = container.querySelector("[data-event=redCI]");
  expect(event?.textContent).toContain("sonnet · high effort");
  expect(event?.querySelector("[data-verdict=fixed]")?.textContent).toBe("fixed → done · commits");
  expect(container.querySelector("[data-event=messages]")?.textContent).toBe("messages→ check");
  expect(container.textContent).toContain("Max fix rounds");
  expect(container.textContent).toContain("revision 2");
  expect(container.querySelector("pre")?.textContent).toContain("+ event messages -> check");
});

test("shows a planner with no rules or events", async () => {
  const container = await show({ ...page, max_fix_rounds: null, events: [] });

  expect(container.textContent).not.toContain("Max fix rounds");
  expect(container.textContent).not.toContain("Events");
  expect(container.querySelector("[data-step=check]")).not.toBeNull();
});
