import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import WorkflowPreviewPage from "./preview.tsx";
import type { WorkflowPreview } from "@cc/wire/view.ts";

vi.mock("@solidjs/router", () => ({ useParams: () => ({ token: "abc" }) }));

const page: WorkflowPreview = {
  name: "v1",
  revision: 2,
  steps: [{ name: "read", command: "", model: "haiku", tools: ["Read", "Grep"], prompt: "", writes: true, resumes: false }],
  rules: { max_fix_rounds: 2, on_failure: "fix", messages: "read" },
  diff: "  maxFixRounds: 2\n- onFailure: \n+ onFailure: fix",
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("shows steps, rules and the diff", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(page), { headers: { ETag: '"1"' } })));
  const { container } = render(() => <WorkflowPreviewPage />);
  await new Promise((r) => setTimeout(r, 0));
  flush();

  expect(container.querySelector("[data-step=read]")?.textContent).toContain("haiku · Read, Grep · writes");
  expect(container.textContent).toContain("revision 2");
  expect(container.querySelector("pre")?.textContent).toContain("+ onFailure: fix");
});
