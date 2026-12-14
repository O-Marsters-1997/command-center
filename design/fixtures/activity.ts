import type { Verb } from "../../packages/wire/src/plan.ts";
import type { ActivityDay, ActivityPage, ActivityRow, ActivityTab, MemoryChart, TrayItem } from "../../packages/wire/src/view.ts";
import { chrome, issueURL, sessionPath } from "./chrome.ts";
import { type Prototype, scope } from "./prototype.ts";

type Event = {
  id: string;
  day: string;
  time: string;
  project: string;
  verb: string;
  glyph: string;
  auto: boolean;
  ref: string;
  title: string;
  detail: string;
  feature: string;
  outcome: string;
  dur: string;
  featureHref: string;
  peak: string;
  peakWarn?: boolean;
  trail: [string, string][];
};

const dates: Record<string, string> = { today: "2026-12-04", yesterday: "2026-12-03", mon: "2026-11-30" };
const verbs: Verb[] = [
  "launch", "kill", "re-run", "retry-push", "remove-worktree", "cancel", "refresh", "follow-up",
  "question", "checks", "push", "merge", "arm",
];

const inScope = (x: { project: string }) => x.project === scope;
const outcome = (id: string) => (id === "all" ? "" : id === "Needs you" ? "attention" : id.toLowerCase());
export const verb = (word: string): Verb => verbs.find((v) => v === word.toLowerCase().replaceAll(" ", "-")) ?? "";

function row(e: Event): ActivityRow {
  return {
    id: Number(e.id.slice(1)),
    queued: `${dates[e.day]}T${e.time}:00Z`,
    glyph: e.glyph,
    action: e.verb,
    auto: e.auto,
    ref: e.ref,
    title: e.title,
    feature: e.feature,
    outcome: outcome(e.outcome),
    outcome_label: e.outcome,
    feature_path: e.featureHref,
    detail: e.detail,
    duration: e.dur,
    trail: e.trail.map(([offset, phase]) => ({ phase, outcome: "", offset })),
    session: sessionPath(e.ref),
    peak_note: e.peak,
    peak_heavy: e.peakWarn ?? false,
  };
}

function tallies(counts: { glyph: string; text: string }[]): ActivityTab[] {
  return counts.map((c) => {
    const [n, ...label] = c.text.split(" ");
    return { label: label.join(" "), value: outcome(label.join(" ")), glyph: c.glyph, count: Number(n), current: false };
  });
}

function memory(p: Prototype): MemoryChart {
  const M = p.VIEW.activity!.memory;
  const series = M.series[M.defaultRange] as { bars: { label: string; value: string; pct: number; over: boolean }[]; ticks: { at: number; label: string }[] };
  const last = series.bars.at(-1)!;
  const [, culprit, runs] = /^Mostly (\S+) across (\d+) runs/.exec(M.caption) ?? [];
  return {
    presets: M.ranges.map((r: string) => ({ label: r, path: "", current: r === M.defaultRange })),
    bars: series.bars.map((b, i) => ({
      start: "",
      end: "",
      pct: b.pct,
      title: `${b.label}, ${b.value}`,
      spike: b.over,
      path: "",
      selected: i === series.bars.length - 1,
    })),
    ticks: series.ticks.map((t) => ({ left: t.at, label: t.label })),
    threshold: M.limitPct,
    caption: {
      label: last.label,
      gb: last.value,
      spike: last.over,
      culprit: culprit ? { Name: culprit, RSS: 0, Runs: Number(runs) } : null,
      breakdown: {
        runs: M.breakdown.map((r: { ref: string; title: string; value: string; procs: [string, string][] }) => ({
          ref: r.ref,
          title: r.title,
          gb: r.value,
          procs: r.procs.map(([args, gb]) => ({ args, gb })),
        })),
        other_gb: M.other[1],
      },
    },
    read_error: "",
    title: M.title,
    note: M.note,
    limit_label: M.limitLabel,
    prev_path: "",
    next_path: "",
    pan_prev_path: "",
    pan_next_path: "",
    zoom_in_path: null,
    zoom_out_path: null,
  };
}

export function activityViews(p: Prototype): Record<string, unknown> {
  const V = p.VIEW.activity!;
  const events = (V.events as Event[]).filter(inScope);
  const counts = V.counts[scope] as Record<string, string>;
  const inProgress: TrayItem[] = V.progress.items
    .filter(inScope)
    .map((i: { id: string; ref: string; verb: string; word: string; glyph: string; title: string; detail: string; trail: [string, string][]; action: { confirm: { title: string; body: string; risk: [string, string][]; action: string } } }) => ({
      id: Number(i.id.slice(1)),
      withdraw: {
        title: i.action.confirm.title,
        body: i.action.confirm.body,
        risk: i.action.confirm.risk.map(([label, value]) => ({ label, value })),
        action: i.action.confirm.action,
      },
      title: i.title,
      detail: i.detail,
      trail: i.trail.map(([offset, phase]) => ({ phase, outcome: "", offset })),
      ticket: issueURL(i.ref),
      verb: verb(i.verb),
      action: i.verb,
      ref: i.ref,
      phase: i.word,
      glyph: i.glyph,
      since: { stamp: "2026-12-04T14:57:00Z" },
      undo_until: "2026-12-04T15:05:00Z",
      auto: false,
      path: sessionPath(i.ref),
    }));
  const base = chrome(p, "/activity", V.title);
  const days: ActivityDay[] = V.days
    .map((d: { id: string; label: string; sub: string; counts: Record<string, { glyph: string; text: string }[]> }) => {
      const t = tallies(d.counts[scope]!);
      return {
        key: d.id,
        label: d.label,
        sub: d.sub,
        counts: Object.fromEntries(t.map((x) => [x.value, x.count])),
        tallies: t,
        rows: events.filter((e) => e.day === d.id).map(row),
      };
    })
    .filter((d: ActivityDay) => d.rows.length > 0);
  const page = {
    ...base,
    tray: { ...base.tray, in_progress: inProgress },
    params: { query: "", outcome: "", verb: "", project: "", feature: "", range: "30d", page: 1 },
    counts: Object.fromEntries(Object.entries(counts).filter(([id]) => id !== "all").map(([id, n]) => [outcome(id), Number(n)])),
    days,
    total: events.length,
    page: 1,
    pages: 1,
    verbs: [...new Set((V.verbs as string[]).map(verb).filter((v) => v !== ""))],
    empty: null,
    tabs: V.outcomes.map((o: { id: string; label: string }) => ({
      label: o.label,
      value: outcome(o.id),
      glyph: "",
      count: Number(counts[o.id]),
      current: o.id === "all",
    })),
    features: V.features.filter(inScope).map((f: { title: string }) => f.title),
    projects: [],
    read_error: "",
    first: 1,
    last: events.length,
    newer_path: "",
    older_path: "",
    clear_path: "/activity",
    filtered: false,
    sub: V.sub,
    search_placeholder: V.search.placeholder,
    ranges: V.ranges.map((r: { id: string; label: string }) => ({ value: r.id, label: r.label })),
    older_note: V.older,
    progress: { title: V.progress.title, count: inProgress.length, aside: "The loop acts on its next tick", empty: V.progress.empty },
  } satisfies ActivityPage;
  return { "/activity": page, "/activity/tray": page.tray, "/memory": memory(p) };
}
