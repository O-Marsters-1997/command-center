import { flush } from "solid-js";
import { cleanup, render } from "@solidjs/testing-library";
import { afterEach, expect, test, vi } from "vitest";
import Settings from "./page.tsx";

let search = "";
vi.mock("@solidjs/router", () => ({
  useLocation: () => ({ search }),
  useNavigate: () => vi.fn(),
}));

const row = (key: string, label: string, text: string, keywords: string[]) => ({
  key, control: "readonly", source: "live", label, help: "", text, number: null, on: null, pct: null,
  slider: false, min: 0, max: 0, unit: "", off: "", options: [], mono: false, default: "", can_reset: false, keywords,
});

const page = {
  copy: { search: "Search settings", empty_title: "Nothing matches", empty_hint: "Try again", clear: "Clear the search", result: ["setting", "settings"] },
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
  const view = render(() => <Settings />);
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

test("search matches keywords and says so when nothing matches", async () => {
  search = "?q=gh";
  expect((await show()).textContent).toContain("1 setting for");
  cleanup();
  search = "?q=zzz";
  expect((await show()).textContent).toContain("Nothing matches");
});
