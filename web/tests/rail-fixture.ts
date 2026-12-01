import type { Rail, RailItem } from "../src/wire/view.ts";

export const emptyRail: Rail = {
  nav: {
    items: [],
    launch: { label: "", path: "/launch", key: "c", icon: "", badge: "", warn: false, current: false },
    scope: "All projects",
    project: null,
    running: 0,
    unscoped: true,
    scopes: [],
  },
  needs_you: [],
  features: [],
  settled: { key: "settled", open: true, items: [] },
  gauges: [],
  health: { observe: { stamp: "" }, stale: false, error: null },
  query: "",
};

export function item(over: Partial<RailItem>): RailItem {
  return {
    url: "sandbox://CC-1",
    ref: "#1",
    title: "Export",
    repo: "repo",
    feature: "billing",
    project: { name: "acme", hue: 1 },
    glyph: "running",
    label: "Running",
    detail: "",
    verb: "",
    pending: false,
    refusal: "",
    reply: false,
    path: "/s/acme/repo/1",
    selected: false,
    started: "",
    updated: { stamp: "" },
    last: "",
    protected: false,
    prurl: "",
    ...over,
  };
}

export function stubApi(routes: Record<string, unknown>) {
  return async (input: string | URL | Request) => {
    const body = routes[new URL(String(input), "http://cc").pathname];
    if (body === undefined) return new Response("not found", { status: 404 });
    return Response.json(body);
  };
}
