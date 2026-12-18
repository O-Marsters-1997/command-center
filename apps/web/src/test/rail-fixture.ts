import type { NavItem, Rail, RailGroup, RailRow } from "@cc/wire/view.ts";

export function navItem(over: Partial<NavItem>): NavItem {
  return { label: "", path: "/", key: "", icon: "ticket", badge: "", warn: false, current: false, ...over };
}

export const emptyRail: Rail = {
  nav: {
    items: [],
    foot: [
      navItem({ label: "Activity", path: "/activity", key: "g a", icon: "activity" }),
      navItem({ label: "Shortcuts", path: "", key: "?", icon: "keys" }),
    ],
    scope: "All projects",
    running: "",
    unscoped: true,
    scopes: [],
  },
  groups: [],
  limits: [],
  health: { observe: { stamp: "" }, stale: false, error: null },
  collapsed: false,
};

export function row(over: Partial<RailRow>): RailRow {
  return {
    url: "sandbox://CC-1",
    path: "/s/acme/repo/1",
    ref: "#1",
    title: "Export",
    feature: "billing",
    glyph: "running",
    alive: over.glyph === undefined || over.glyph === "running",
    trail: "12m",
    current: false,
    unread: false,
    protected: false,
    ...over,
  };
}

export function group(over: Partial<RailGroup>): RailGroup {
  return { key: "running", title: "Running", count: "1", open: true, rows: [row({})], see_all: "", ...over };
}

export function stubApi(routes: Record<string, unknown>) {
  return async (input: string | URL | Request) => {
    const body = routes[new URL(String(input), "http://cc").pathname];
    if (body === undefined) return new Response("not found", { status: 404 });
    return Response.json(body);
  };
}
