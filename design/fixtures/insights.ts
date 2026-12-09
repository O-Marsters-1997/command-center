import type { Metric, ReworkMetric } from "../../packages/wire/src/insight.ts";
import type {
  BandView,
  ChartWire,
  KPIView,
  Page,
  ReworkWire,
  SectionCopy,
  SpendWire,
  StageRow,
  TileView,
} from "../../packages/wire/src/insights.ts";
import type { Gauge, ScopeTab } from "../../packages/wire/src/viewkit.ts";
import { sessionPath, stamp } from "./chrome.ts";
import { type Prototype, scope } from "./prototype.ts";

type Loose = Record<string, any>;

const range = "7d";
const hours = 7 * 24;
const metric: Metric = "tokens";
const rework: ReworkMetric = "green";
const chartSrc = "/api/insights/chart";
const spendSrc = "/api/insights/spend";
const reworkSrc = "/api/insights/rework";
const bandGlyphs = ["done", "running", "failed"];

const hoursAgo = (h: number) => new Date(Date.parse(stamp) - h * 36e5).toISOString().replace(".000Z", "Z");
const daysAgo = (d: number) => `${new Date(Date.parse(stamp) - d * 864e5).toISOString().slice(0, 10)}T00:00:00Z`;

const tab = (label: string, path: string, current: boolean): ScopeTab => ({ label, path, count: 0, current, mark: { name: "" } });

const section = (c: Loose, empty = ""): SectionCopy => ({ title: c.title, note: c.note, empty: c.empty ?? empty });

function tile(m: Loose, path: string, current: boolean): TileView {
  return {
    Metric: m.id as Metric,
    Median: m.median ?? 0,
    N: m.dots?.length ?? 0,
    Change: null,
    Spark: [],
    label: m.label,
    figure: m.figure,
    chip: String(m.delta).replace(/ (on|in) the prior .*$/, ""),
    path,
    spark: "",
    current,
  };
}

export function insightsViews(p: Prototype): Record<string, unknown> {
  const V = p.VIEW.insights!;
  const v: Loose = V.byRange[range][scope];
  const tokens: Loose = v.perTicket.find((m: Loose) => m.id === metric);
  const green: Loose = v.rework.find((k: Loose) => k.id === rework);
  const mergedAt: string[] = tokens.dots.map((d: Loose) => hoursAgo((1 - d.x) * hours));
  const unique = (xs: string[]) => [...new Set(xs)];

  const tiles: TileView[] = v.perTicket.map((m: Loose) => tile(m, `/insights?metric=${m.id}`, m.id === metric));
  const reworkTiles: TileView[] = v.rework.map((k: Loose) => tile(k, `/insights?rework=${k.id}`, k.id === rework));
  const stageRow = (r: Loose, top: boolean): StageRow => ({
    label: r.label,
    hue: "",
    tokens: r.tokens,
    pct: r.share,
    width: String(r.width),
    top,
  });
  const stageRows = v.stages.rows.map((r: Loose, i: number) => stageRow(r, i === 0));
  const weeks = green.cols.map((c: Loose, i: number) => ({ Start: daysAgo(green.cols.length - 1 - i), Hit: c.hit, Miss: c.rest }));

  const limits: Gauge[] = V.limits.rows.map((r: Loose) => ({
    label: r.label,
    pct: r.pct,
    calibrating: false,
    cc_pct: 0,
    resets_at: stamp,
    resets_in: r.sub.replace(/^Resets /, ""),
    no_reading: false,
    stale: false,
    read_at: stamp,
    read_ago: "",
  }));

  const page = {
    params: { range, metric, rework, view: "ticket", repo: "", feature: "" },
    scope: v.sub,
    repos: unique(v.merged.rows.map((r: Loose) => r.repo)).map((r) => tab(r, `/insights?repo=${r}`, false)),
    features: unique(v.merged.rows.map((r: Loose) => r.feature)).map((f) => tab(f, "", false)),
    ranges: [
      ["7d", "7d"],
      ["30d", "30d"],
      ["90d", "90d"],
      ["all", "All time"],
    ].map(([id, label]) => tab(label!, `/insights?range=${id}`, id === range)),
    views: [tab("Each ticket", "/insights", true), tab("By week", "/insights?view=week", false)],
    tiles,
    merged: v.merged.rows.map((r: Loose, i: number) => ({
      ticket: r.ref,
      title: r.title,
      href: sessionPath(r.ref),
      feature: r.feature,
      merged_at: mergedAt[i]!,
      spend: r.spend,
      tokens: r.tokens,
      wall: r.wall,
      pushes: Number(r.pushes),
    })),
    cost: {
      Tiles: tiles,
      Selected: metric,
      Dots: tokens.dots.map((d: Loose, i: number) => ({ Ticket: d.ref, Title: d.title, MergedAt: mergedAt[i]!, Value: d.y, Rolling: tokens.median })),
      Buckets: [],
      RangeMedian: tokens.median,
      Calibrating: false,
    },
    limits,
    chart_src: chartSrc,
    spend_src: spendSrc,
    copy: {
      cost: section(V.copy.cost, "No runs in this range."),
      per_ticket: section(V.copy.perTicket, "No merged tickets in this range."),
      rework: section(V.copy.rework, "No merged tickets in this range."),
      stages: section(V.copy.stages),
      parks: section(V.copy.parks),
      jobs: section(V.copy.jobs),
      hotspots: section(V.copy.hotspots),
      pairs: section(V.copy.pairs),
      limits_note: V.limits.note,
    },
    kpis: v.kpis as KPIView[],
    hotspots: v.hotspots.map((h: Loose) => ({
      path: h.path,
      generated: h.generated,
      tickets: Number(h.tickets),
      repeats: Number(h.repeats),
      share: 0,
    })),
    pairs: v.pairs.map((x: Loose) => ({ a: x.a, b: x.b, a_name: x.a, b_name: x.b, path: x.path })),
    rework: { Tiles: reworkTiles, Selected: rework, Weeks: weeks, Histogram: [], Columns: [] },
    rework_src: reworkSrc,
    rework_view: reworkTiles,
    parks: v.parks.map((r: Loose) => ({ reason: r.reason, example: r.example, times: Number(r.times), tokens: r.tokens, share: 0 })),
    jobs: v.jobs.map((r: Loose) => ({ name: r.name, repo: r.repo, failures: Number(r.failures), fix_tokens: r.fix, share: 0 })),
    stages: { Order: [], Source: "observed", Share: [], Bars: [], Skills: [], Unrecorded: 0 },
    stage_flow: stageRows,
    stage_ranked: stageRows,
    stage_bars: v.stages.bars.map((b: Loose) => ({ label: b.repo, rows: b.rows.map((r: Loose) => stageRow(r, false)) })),
    stage_bars_by: V.copy.stages.byRepo,
    stage_source: V.copy.stages.source,
    skills: [],
    bands: v.bands.map(
      (b: Loose, i: number): BandView => ({ label: b.label, glyph: bandGlyphs[i] ?? "", share: b.share, tokens: b.tokens, wall: b.wall, count: Number(b.count) }),
    ),
    empty: null,
  } satisfies Page;

  const chart = {
    unit: metric,
    view: "ticket",
    dots: tokens.dots.map((d: Loose, i: number) => ({
      ticket: d.ref,
      title: d.title,
      href: sessionPath(d.ref),
      merged_at: mergedAt[i]!,
      value: d.y,
      rolling: tokens.median,
    })),
    buckets: [],
    range_median: tokens.median,
  } satisfies ChartWire;

  const spend = {
    unit: "usd",
    days: v.cost.bars.map((b: Loose, i: number) => ({ start: daysAgo(v.cost.bars.length - 1 - i), usd: b.value })),
  } satisfies SpendWire;

  const reworkChart = {
    metric: rework,
    weeks: weeks.map((w: Loose) => ({ start: w.Start, hit: w.Hit, miss: w.Miss })),
    histogram: [],
  } satisfies ReworkWire;

  return {
    "/insights": page,
    [chartSrc.slice(4)]: chart,
    [spendSrc.slice(4)]: spend,
    [reworkSrc.slice(4)]: reworkChart,
  };
}
