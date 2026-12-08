import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import ReposPage from "./page.tsx";
import type { ReposPage as ReposView, RepoRow, RepoSearch } from "@cc/wire/view.ts";
import { interact } from "../../test/diagnostics.ts";

const row = (full_name: string, project: string, extra: Partial<RepoRow> = {}): RepoRow => ({
  full_name,
  tracked: true,
  path: `/repos/${full_name}`,
  refused_branch: "",
  project,
  glyph: "done",
  status: "Checks passed",
  open_tickets: 2,
  count: "2 open",
  base: "main",
  worktrees: 1,
  synced: "3m ago",
  badge: "Ready",
  action: { label: "Refresh", path: `/api/repos/${full_name}/refresh`, queued: false },
  steps: [],
  offers: [],
  ...extra,
});

const page = (soloProject: string): ReposView =>
  ({
    last_import_error: null,
    empty: null,
    groups: [
      {
        scope: { label: "acme", kind: "project", value: "acme", path: "" },
        anchor: "p-acme",
        count: 1,
        tickets: 2,
        running: 1,
        rows: [
          row("acme/alpha", "acme", {
            offers: [
              { feature: "project:y", state: "available", tickets: 2, ready: 0, repo: "acme/alpha", path: "", other_repos: [] },
              { feature: "project:x", state: "done", tickets: 0, ready: 1, repo: "acme/alpha", path: "/f/project:x/launch", other_repos: [] },
            ],
          }),
        ],
      },
      {
        scope: { label: "No project", kind: "repo", value: "", path: "" },
        anchor: "p-",
        count: 1,
        tickets: 0,
        running: 0,
        rows: [
          row("acme/solo", soloProject, {
            glyph: "failed",
            status: "Failed: squash-only merges",
            open_tickets: 0,
            count: "Refused",
          }),
        ],
      },
    ],
    projects: [{ name: "acme" }],
    shipped: { on: false, hidden: 2, path: "/repos?shipped=1" },
    new_project: { repos: ["acme/alpha", "acme/solo"] },
  }) as unknown as ReposView;

const hit = (full_name: string, extra: Partial<RepoRow> = {}): RepoRow =>
  row(full_name, "", { tracked: false, glyph: "pending", badge: "", ...extra });

const posts: { path: string; body: URLSearchParams }[] = [];
let solo = "";
const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
  if (init?.method === "POST") {
    posts.push({ path: url, body: init.body as URLSearchParams });
    if (url === "/api/repos/acme/solo/project") solo = String((init.body as URLSearchParams).get("project"));
    return new Response(null, { status: 204 });
  }
  if (url.startsWith("/api/repos/search")) {
    const search: RepoSearch = { query: "api", rows: [hit("acme/api"), hit("acme/payments-api", { refused_branch: "master" })], search_error: "" };
    return Response.json(search);
  }
  return new Response(JSON.stringify(page(solo)), { headers: { ETag: `"${solo}"` } });
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  fetchMock.mockClear();
  posts.length = 0;
  solo = "";
});

async function settle() {
  await new Promise((r) => setTimeout(r, 0));
  flush();
}

test("renders groups, rows, offers and the new project form from the view model", async () => {
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <ReposPage />);
  await settle();

  expect(container.querySelector("[data-scope=project] h2")?.textContent).toContain("acme");
  expect(container.querySelector("[data-scope=repo] h2")?.textContent).toContain("No project");
  expect(container.querySelector("[data-scope=repo] [data-hue]")).toBeNull();
  const alpha = container.querySelector("a[href='/repos/acme/alpha']")!.closest("li")!;
  expect(alpha.querySelector("[data-part=counts]")?.textContent).toContain("2 open");
  expect(alpha.querySelector("[data-part=status]")?.textContent).toContain("main");
  expect(
    container.querySelector("[data-scope=repo] a[href='/repos/acme/solo']")!.closest("li")!.textContent,
  ).toContain("Refused");
  const offers = container.querySelector("ul[aria-label='features of acme/alpha']")!;
  expect(offers.textContent).toContain("Import 2 tickets");
  expect(offers.textContent).toContain("Imported");
  expect(offers.querySelector("a[href='/f/project:x/launch']")?.textContent).toBe("Launch 1 ready");
  expect(container.querySelector("[data-scope=project]")?.textContent).toContain(
    "1 repo · 2 tickets · 1 running",
  );
  expect(alpha.querySelector("[data-part=counts]")?.textContent).toContain("1 worktree");
  expect(alpha.querySelector("[data-part=sync]")?.textContent).toBe("3m ago");
  expect(container.querySelector("#new-project")).toBeNull();
  expect(container.querySelector("[role=alert] a[href='/repos/acme/solo']")?.textContent).toContain("fix it");
  expect(container.textContent).toContain("2 shipped items hidden.");
  expect(container.querySelector("a[href='/repos?shipped=1']")?.textContent).toBe("Show shipped");
});

test("New project opens a dialog listing the repos and posts the form", async () => {
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <ReposPage />);
  await settle();
  const open = [...container.querySelectorAll("button")].find((b) => b.textContent === "New project")!;

  await interact("open new project", async () => {
    open.click();
    await settle();
  });
  const form = document.querySelector<HTMLFormElement>("#new-project")!;
  expect(form.querySelectorAll("input[name=repo]")).toHaveLength(2);
  form.querySelector<HTMLInputElement>("input[name=name]")!.value = "beta";

  await interact("create project", async () => {
    form.requestSubmit();
    await settle();
    await settle();
  });
  expect(posts[0]?.path).toBe("/api/projects");
  expect(posts[0]?.body.get("name")).toBe("beta");
  expect(document.querySelector("#new-project")).toBeNull();
});

test("searching lists hits and Track posts the repo", async () => {
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <ReposPage />);
  await settle();
  const input = container.querySelector<HTMLInputElement>("input[type=search]")!;
  input.value = "api";
  input.dispatchEvent(new InputEvent("input", { bubbles: true }));
  await new Promise((r) => setTimeout(r, 350));
  await settle();

  const hits = container.querySelectorAll('[aria-label="repos found"] > div');
  expect(hits).toHaveLength(2);
  expect(hits[1]?.textContent).toContain("Refused: master");
  expect(hits[1]?.querySelector("button")).toBeNull();

  await interact("track acme/api", async () => {
    hits[0]!.querySelector<HTMLButtonElement>("button")!.click();
    await settle();
  });
  expect(posts).toHaveLength(1);
  expect(posts[0]?.path).toBe("/api/repos/track");
  expect(Object.fromEntries(posts[0]!.body)).toEqual({ repo: "acme/api" });
});

test("Refresh posts the row's action path", async () => {
  vi.stubGlobal("fetch", fetchMock);
  const { container } = render(() => <ReposPage />);
  await settle();
  const alpha = container.querySelector("a[href='/repos/acme/alpha']")!.closest("li")!;
  const refresh = alpha.querySelector<HTMLButtonElement>("[data-part=acts] button[type=button]")!;
  expect(refresh.textContent).toBe("Refresh");

  await interact("refresh acme/alpha", async () => {
    refresh.click();
    await settle();
  });
  expect(posts.map((p) => p.path)).toEqual(["/api/repos/acme/alpha/refresh"]);
});
