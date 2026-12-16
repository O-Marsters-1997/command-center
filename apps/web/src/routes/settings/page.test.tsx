import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import Settings from "./page.tsx";

let search = "";

const row = (key: string, label: string, text: string, keywords: string[]) => ({
  key, control: "readonly", source: "live", label, help: "", text, number: null, on: null, pct: null,
  slider: false, min: 0, max: 0, unit: "", off: "", options: [], mono: false, default: "", can_reset: false, keywords,
});

const page = {
  copy: { title: "Settings", back: "Back to app", search_crumb: "Search", search: "Search settings", empty_title: "Nothing matches", empty_hint: "Try again", clear: "Clear the search", result: ["setting", "settings"] },
  nav: [
    { group: "Set up", sections: [
      { id: "account", label: "Account", icon: "home", groups: [{ title: "GitHub", rows: [row("github.login", "Signed in as", "me", ["gh"])] }] },
    ] },
  ],
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function show() {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(page), { headers: { ETag: '"1"' } })));
  const view = render(() => <Settings search={search} onGo={() => {}} onLeave={() => {}} />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  return view.container;
}

test("renders the rows it was sent", async () => {
  search = "";
  const c = await show();
  expect(c.textContent).toContain("Signed in as");
  expect(c.textContent).toContain("me");
});

test("an owner row saves on change, offers Undo and posts the undo it was handed", async () => {
  search = "";
  const owner = { ...row("max_agents", "Agents", "4", []), control: "number", source: "owner", default: "1", can_reset: true };
  const ownerPage = {
    copy: { ...page.copy, undo: "Undo", undone: "Put back", reset: "Reset", gives: "config.toml gives" },
    nav: [{ group: "Agents", sections: [{ id: "agents", label: "Agents", icon: "machine", groups: [{ title: "Running at once", rows: [owner] }] }] }],
  };
  const saved = { toast: "Saved.", row: owner, undo: { key: "max_agents", value: "1", reset: false } };
  const fetchMock = vi.fn(async (_url: string, init?: RequestInit) =>
    init?.method === "POST"
      ? new Response(JSON.stringify(saved), { headers: { "Content-Type": "application/json" } })
      : new Response(JSON.stringify(ownerPage), { headers: { ETag: '"2"' } }),
  );
  vi.stubGlobal("fetch", fetchMock);
  const view = render(() => <Settings search={search} onGo={() => {}} onLeave={() => {}} />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  const c = view.container;
  expect(c.textContent).toContain("config.toml gives 1");

  const input = c.querySelector<HTMLInputElement>("input[aria-label=Agents]")!;
  input.value = "5";
  input.dispatchEvent(new Event("change", { bubbles: true }));
  await new Promise((r) => setTimeout(r, 0));
  flush();
  expect(c.textContent).toContain("Saved.");

  c.querySelector<HTMLButtonElement>("[data-component=toast] button")!.click();
  await new Promise((r) => setTimeout(r, 0));
  flush();
  const bodies = fetchMock.mock.calls.filter(([, i]) => i?.method === "POST").map(([, i]) => String(i!.body));
  expect(bodies).toEqual(["key=max_agents&value=5", "key=max_agents&value=1"]);
  expect(c.textContent).toContain("Put back");
});

test("a usage window shows a meter and the pause slider reads Off at 0", async () => {
  search = "";
  const meter = { ...row("spend.five_hour", "Five-hour window", "42", []), control: "meter", pct: 42 };
  const slider = {
    ...row("spend_limit_5h", "Pause launching at", "0", []),
    control: "number", source: "owner", slider: true, number: 0, max: 100, unit: "%", off: "Off",
  };
  const usage = {
    copy: page.copy,
    nav: [{ group: "Agents and AI", sections: [{ id: "usage", label: "Usage limits", icon: "chart", groups: [{ title: "Usage", rows: [meter, slider] }] }] }],
  };
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(usage), { headers: { ETag: '"3"' } })));
  const view = render(() => <Settings search={search} onGo={() => {}} onLeave={() => {}} />);
  await new Promise((r) => setTimeout(r, 0));
  flush();
  const c = view.container;
  expect(c.querySelector("[role=meter]")!.getAttribute("aria-valuenow")).toBe("42");
  expect(c.querySelector("input[type=range]")).not.toBeNull();
  expect(c.textContent).toContain("Off");
});

test("search matches keywords and says so when nothing matches", async () => {
  search = "?q=gh";
  expect((await show()).textContent).toContain("1 setting for");
  cleanup();
  search = "?q=zzz";
  expect((await show()).textContent).toContain("Nothing matches");
});
