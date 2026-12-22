import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import WorkflowPreviewPage from "./preview.tsx";
import type { WorkflowPreview } from "@cc/wire/view.ts";

vi.mock("@solidjs/router", () => ({ useParams: () => ({ token: "abc" }) }));

const page: WorkflowPreview = {
  name: "v2",
  revision: 2,
  steps: [
    {
      name: "check",
      command: "verify",
      model: "",
      tools: [],
      prompt: "",
      resumes: false,
      judges: "commit",
      routes: [
        { verdict: "passed", to: "done", commits: false },
        { verdict: "failed", to: "fix", commits: true },
      ],
    },
  ],
  rules: { max_fix_rounds: 2, red_ci: "fix", review_comments: "", conflicts: "", messages: "" },
  diff: "  maxFixRounds: 2\n- redCI: \n+ redCI: fix",
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("shows steps, routes, rules and the diff", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(page), { headers: { ETag: '"1"' } })));
  const { container } = render(() => <WorkflowPreviewPage />);
  await new Promise((r) => setTimeout(r, 0));
  flush();

  const step = container.querySelector("[data-step=check]");
  expect(step?.textContent).toContain("verify · judges commit");
  expect(step?.querySelector("[data-verdict=passed]")?.textContent).toBe("passed → done");
  expect(step?.querySelector("[data-verdict=failed]")?.textContent).toBe("failed → fix · commits");
  expect(container.textContent).toContain("revision 2");
  expect(container.querySelector("pre")?.textContent).toContain("+ redCI: fix");
});
