import type { GlyphWord } from "../../packages/wire/src/plan.ts";
import type {
  Chrome,
  KeyGroup,
  Limit,
  NavItem,
  Palette,
  PaletteEntry,
  PaletteGroup,
  Rail,
  RailGroup,
  ScopeChoice,
  Tray,
} from "../../packages/wire/src/view.ts";
import { type Prototype, scope, scoped } from "./prototype.ts";

export const stamp = "2026-12-08T12:00:00Z";

const pages: Record<string, string> = {
  "home.html": "/",
  "factory.html": "/factory",
  "tickets.html": "/tickets",
  "insights.html": "/insights",
  "projects.html": "/repos",
  "activity.html": "/activity",
  "logs.html": "/logs",
  "settings.html": "/settings",
  "feature.html": "/f/talk",
  "session.html": "/s/olly/command-center/212",
};

export function pagePath(href: string): string {
  return pages[href.split("?")[0] ?? ""] ?? "/";
}

export function sessionPath(ref: string): string {
  const [repo, n] = ref.split("#");
  if (!repo) return `/s/olly/command-center/${n}`;
  return repo.includes("/") ? `/s/${repo}/${n}` : `/s/olly/${repo}/${n}`;
}

export function issueURL(ref: string): string {
  return `https://github.com${sessionPath(ref).slice(2).replace(/\/(\d+)$/, "/issues/$1")}`;
}

export function refOf(p: Prototype, id: string): string {
  const home = p.VIEW.home!;
  const known = [...home.needs, ...home.running, ...home.next].find((item: { id: string }) => item.id === id);
  if (known) return known.ref;
  const n = id.replace(/\D/g, "");
  if (id.startsWith("s")) return `#${n}`;
  return id.startsWith("acme") ? `acme/web#${n}` : `job-scraper#${n}`;
}

const keys = (k: string) => k.toLowerCase();

function nav(p: Prototype, current: string, items: { label: string; href: string; icon: string; key: string; badge?: unknown; warn?: string; aside?: string }[]): NavItem[] {
  return items.map((item) => ({
    label: item.label,
    path: pagePath(item.href),
    key: keys(item.key),
    icon: item.icon,
    badge: item.warn ?? item.aside ?? (item.badge ? scoped(item.badge as Record<string, string>) : ""),
    warn: item.warn !== undefined,
    current: pagePath(item.href) === current,
  }));
}

function limits(p: Prototype): Limit[] {
  return p.SHELL.limits.map((l: Omit<Limit, "warn">) => ({ ...l, warn: l.pct >= 80 }));
}

function scopes(p: Prototype, current: string): ScopeChoice[] {
  return p.SHELL.scopes.map((s: { id: string; name: string; key: string; running: string }) => ({
    label: s.name,
    kind: s.id === "all" ? "all" : "project",
    value: s.id === "all" ? "" : s.id,
    path: s.id === "all" ? current : `${current}?project=${s.id}`,
    key: s.key,
    running: s.running,
    current: s.id === scope,
  }));
}

const groupKeys: Record<string, string> = { needs: "needs_you", running: "running", queued: "queued", done: "done" };

function rail(p: Prototype, current: string): Rail {
  const shell = p.SHELL;
  const groups: RailGroup[] = shell.rail.groups.map(
    (g: { key: string; word: string; glyph: GlyphWord; collapsed?: boolean; rows: { id: string; project: string; title: string; feature: string; glyph?: GlyphWord; trail: { text?: string; unread?: boolean } }[] }) => {
      const lead = g.key === "needs" ? [{ ...shell.rail.current, glyph: "attention", trail: shell.rail.current.trail.needs }] : [];
      const rows = [...lead, ...g.rows]
        .filter((r) => r.project === scope)
        .map((r) => {
          const ref = refOf(p, r.id);
          return {
            url: issueURL(ref),
            path: sessionPath(ref),
            ref,
            title: r.title,
            feature: r.feature,
            glyph: r.glyph ?? g.glyph,
            trail: r.trail.text ?? "",
            unread: r.trail.unread === true,
            current: sessionPath(ref) === current,
          };
        });
      return {
        key: groupKeys[g.key] ?? g.key,
        title: g.word,
        count: g.key === "done" ? String(scoped(shell.rail.doneCount)) : String(rows.length),
        open: !g.collapsed,
        rows,
        see_all: g.key === "done" ? "/tickets?filter=done" : "",
      };
    },
  );
  const self = scopes(p, current).find((s) => s.current)!;
  return {
    nav: {
      items: nav(p, current, shell.nav),
      foot: [
        ...nav(p, current, shell.foot),
        { label: "Shortcuts", path: "", key: "?", icon: "keys", badge: "", warn: false, current: false },
      ],
      scope: self.label,
      running: self.running,
      unscoped: false,
      scopes: scopes(p, current),
    },
    groups,
    limits: limits(p),
    health: { observe: { stamp }, stale: false, error: null },
    collapsed: false,
  };
}

function palette(p: Prototype): Palette {
  const entries: PaletteEntry[] = p.SHELL.palette.map((e: { kind: string; glyph: string; title: string; meta: string; href?: string }) => {
    const kind = e.kind.toLowerCase();
    const ref = e.meta.split(" · ")[0] ?? "";
    const path =
      kind === "session"
        ? sessionPath(ref)
        : kind === "feature"
          ? `/f/${Object.entries(p.VIEW.feature!.features).find(([, f]) => (f as { title: string }).title === e.title)?.[0] ?? "talk"}`
          : pagePath(e.href ?? "");
    return { kind, glyph: (e.glyph || "") as GlyphWord, title: e.title, meta: kind === "page" ? keys(e.meta) : e.meta, path };
  });
  const groups: PaletteGroup[] = [];
  for (const entry of entries) {
    const label = `${entry.kind[0]!.toUpperCase()}${entry.kind.slice(1)}s`;
    const group = groups.find((g) => g.label === label);
    if (group) group.entries.push(entry);
    else groups.push({ label, entries: [entry] });
  }
  return { groups };
}

function keymap(p: Prototype): KeyGroup[] {
  return p.SHELL.keymap.map((g: { title: string; rows: [string, string][] }) => ({
    title: g.title,
    rows: g.rows.map(([k, does]) => ({ keys: k, does })),
  }));
}

const tray: Tray = { glyph: "", in_progress: [], recent: [] };

export function chrome(p: Prototype, current: string, title: string): Chrome {
  return {
    observe: { stamp },
    observe_stale: false,
    last_error: null,
    limits: limits(p),
    spend_paused: null,
    refused_repos: [],
    open_tickets: Number(scoped(p.SHELL.nav.find((n: { id: string }) => n.id === "tickets").badge)),
    page_title: title,
    home: current === "/",
    crumbs: [],
    repo_scope: "",
    feature_scope: "",
    project_scope: scope,
    nav: nav(p, current, p.SHELL.nav),
    tray,
    launch_in_page: false,
  };
}

export function shellViews(p: Prototype, pagePaths: string[]): Record<string, unknown> {
  const views: Record<string, unknown> = { "/keymap": keymap(p), "/activity/tray": tray };
  for (const page of pagePaths) {
    const q = new URLSearchParams({ current: page });
    views[`/rail?${q}`] = rail(p, page);
    views[`/palette?${q}`] = palette(p);
  }
  return views;
}
