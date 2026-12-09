import type { Factory, FeatureWaves, Row } from "../../packages/wire/src/view.ts";
import type { ScopeTab } from "../../packages/wire/src/viewkit.ts";
import { type Prototype, scope } from "./prototype.ts";
import { blankRow } from "./tickets.ts";

type ProtoTicket = {
  id: string;
  featureId: string;
  feature: string;
  project: string;
  ref: string;
  repo: string;
  title: string;
  stage: Row["stage"];
  glyph: string;
  word: string;
  time?: string;
  line?: string;
  last?: string;
  turn?: string;
  spin?: boolean;
  pr?: string;
};

type ProtoFeature = {
  id: string;
  project: string;
  title: string;
  line: string;
  pct: number;
  waves: [string, string][];
  next: string;
};

function ticketRow(t: ProtoTicket): Row {
  return {
    ...blankRow(t.ref),
    repo: t.repo,
    feature: t.featureId,
    project: t.project,
    title: t.title,
    stage: t.stage,
    step: t.turn ?? "",
    label: t.word,
    detail: t.line ?? "",
    last: t.last ?? "",
    glyph: t.glyph,
    alive: !!t.spin,
    elapsed: t.time ?? "",
    pr_number: t.pr ? Number(t.pr.replace(/\D/g, "")) : 0,
    feature_title: t.feature,
  } satisfies Row;
}

function waves(f: ProtoFeature): FeatureWaves {
  return {
    name: f.title,
    path: `/f/${f.id}`,
    line: f.line,
    pct: f.pct,
    next: f.next,
    waves: f.waves.map(([glyph, text]) => {
      const [name = "", ...rest] = text.split(" · ");
      return { name, glyph, word: "", line: rest.join(" · "), note: "", tickets: [] };
    }),
  };
}

const noTab: ScopeTab = { label: "", path: "", count: 0, current: false, mark: { name: "" } };

export function factoryViews(p: Prototype): Record<string, unknown> {
  const v = p.VIEW.factory!;
  const byId = new Map((v.tickets as ProtoTicket[]).map((t) => [t.id, t]));
  const ticket = (id: string) => byId.get(id)!;
  const inScope = (id: string) => ticket(id).project === scope && ticket(id).stage !== "working";
  const n = v.counts[scope].n as Record<string, string>;
  const free = v.slots.free as { text: string; sub: string }[];

  const factory = {
    scope: { all_projects: noTab, projects: [], features: [], repos: [], clear: "" },
    counts: { working: Number(n.working), needs_you: 0, reviewing: Number(n.review), merged: Number(n.merged) },
    pause: { cause: "", line: "", action: { label: v.pauseVerb.label, verb: "", path: "", primary: false } },
    lanes: [],
    lane_tabs: [],
    expand_all: "",
    collapse_all: "",
    floor_path: "",
    poll_seconds: 0,
    tab: "queue",
    sub: v.sub[scope],
    kpis: (v.kpis[scope] as [string, string, string][]).map(([label, value, sub]) => ({ label, value, sub })),
    queue: (v.queue.rows as { id: string; pos: string; line: string }[])
      .filter((r) => inScope(r.id))
      .map((r) => ({ pos: Number(r.pos), row: ticketRow(ticket(r.id)), line: r.line })),
    queue_note: v.queue.note,
    queue_empty: v.queue.empty,
    waiting: (v.waiting.ids as string[]).filter(inScope).map((id) => ticketRow(ticket(id))),
    waiting_note: v.waiting.note,
    waiting_empty: v.waiting.empty,
    slots: {
      aside: v.slots.aside,
      free: free.length,
      free_label: free[0]?.text ?? "",
      free_note: free[0]?.sub ?? "",
      pct: v.slots.pct,
      running: (v.slots.ids as string[]).map((id) => ticketRow(ticket(id))),
    },
    waves: (v.features as ProtoFeature[]).filter((f) => f.project === scope).map(waves),
    paused: null,
    empty: null,
  } satisfies Factory;

  return { "/factory": factory };
}
