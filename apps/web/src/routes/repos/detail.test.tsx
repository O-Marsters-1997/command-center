import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import RepoDetail from "./detail.tsx";
import type { RepoPage } from "@cc/wire/view.ts";

vi.mock("@solidjs/router", () => ({ useParams: () => ({ owner: "acme", name: "web" }) }));

const page = {
  title: "acme/web",
  remote: "git@github.com:acme/web.git",
  known: true,
  ready: true,
  glyph: "done",
  status: "Checks passed",
  banner: { glyph: "done", text: "", steps: [] },
  kpis: [
    { label: "Worktrees", value: "1" },
    { label: "Disk", value: "3.0 MiB" },
    { label: "Last sync", value: "never" },
  ],
  checks: [{ label: "clone", glyph: "done", meta: "" }],
  worktrees: [{ path: "/wt/web-cc-1", ref: "cc-1", glyph: "running", size: "3.0 MiB", age: "2m ago", session: "#1" }],
  protected: ["infra/**"],
  settings: [{ label: "Settings from", value: "origin/main", mono: true }],
  offers: [],
  remove_risk: { title: "Remove acme/web?", body: "Stops tracking.", risk: [], action: "remove" },
  last_import_error: null,
  tickets: { sections: [] },
} as unknown as RepoPage;

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("renders worktrees with size and age, protected paths and settings", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(page), { headers: { ETag: '"1"' } })));
  const { container } = render(() => <RepoDetail />);
  await new Promise((r) => setTimeout(r, 0));
  flush();

  const row = container.querySelector("table[aria-label=worktrees] tbody tr")!;
  expect(row.textContent).toContain("/wt/web-cc-1");
  expect(row.textContent).toContain("3.0 MiB");
  expect(row.textContent).toContain("2m ago");
  expect(container.textContent).toContain("infra/**");
  expect(container.textContent).toContain("origin/main");
});
