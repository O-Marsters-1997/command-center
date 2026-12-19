import { areaY, barY, defineChart, dot, lineY, ruleY } from "@tanstack/charts";
import { scaleBand } from "@tanstack/charts/scales/band";
import { scaleLinear } from "@tanstack/charts/scales/linear";
import { scaleUtc } from "@tanstack/charts/scales/time";
import { tooltip } from "@tanstack/charts/tooltip";

export type ChartWire = {
  unit: string;
  view: "ticket" | "week";
  dots: {
    ticket: string;
    title: string;
    href: string;
    merged_at: string;
    value: number;
    rolling: number;
  }[];
  buckets: { start: string; median: number; n: number }[];
  range_median: number;
};

export type Dot = {
  ticket: string;
  title: string;
  href: string;
  merged: Date;
  value: number;
  rolling: number;
};
export type Bucket = { week: Date; value: number; n: number };

export const AREA_ID = "insights-area";

export const accent = (): string =>
  getComputedStyle(document.documentElement).getPropertyValue("--color-chart-1").trim() || "gray";

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null;
}

export function parseWire(raw: unknown): ChartWire {
  if (
    !isRecord(raw) ||
    !Array.isArray(raw.dots) ||
    !Array.isArray(raw.buckets)
  ) {
    throw new Error("chart response is malformed");
  }
  if (
    (raw.view !== "ticket" && raw.view !== "week") ||
    typeof raw.unit !== "string" ||
    typeof raw.range_median !== "number"
  ) {
    throw new Error("chart response is malformed");
  }
  return raw as ChartWire;
}

export type TicketWire = { steps: { at: string; tokens: number }[] | null };

export function parseTicketWire(raw: unknown): TicketWire {
  if (!isRecord(raw) || !(raw.steps === null || Array.isArray(raw.steps))) {
    throw new Error("chart response is malformed");
  }
  return raw as TicketWire;
}

export const stepsOf = (wire: TicketWire): { at: Date; tokens: number }[] =>
  (wire.steps ?? []).map((s) => ({ at: new Date(s.at), tokens: s.tokens }));

export const dotsOf = (wire: ChartWire): Dot[] =>
  wire.dots.map((d) => ({ ...d, merged: new Date(d.merged_at) }));

export const bucketsOf = (wire: ChartWire): Bucket[] =>
  wire.buckets.map((b) => ({
    week: new Date(b.start),
    value: b.median,
    n: b.n,
  }));

export function formatValue(unit: string, v: number): string {
  switch (unit) {
    case "tokens":
      return v >= 1e6
        ? `${(v / 1e6).toFixed(1)}M`
        : v >= 1e3
          ? `${(v / 1e3).toFixed(1)}k`
          : v.toFixed(0);
    case "usd":
      return `$${v.toFixed(2)}`;
    case "pct":
      return `${v > 0 && v < 1 ? v.toFixed(2) : v.toFixed(1)}%`;
    case "seconds": {
      const s = Math.round(v);
      if (s >= 3600)
        return `${Math.floor(s / 3600)}h ${String(Math.floor((s % 3600) / 60)).padStart(2, "0")}m`;
      return s >= 60 ? `${Math.floor(s / 60)}m` : `${s}s`;
    }
    default:
      return v.toFixed(0);
  }
}

export const formatDay = (d: Date): string =>
  d.toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  });

export function gradientStops(color: string, top: number) {
  return [
    { offset: 0, color, opacity: 0 },
    { offset: 1, color, opacity: top },
  ];
}

const axisText = { tickLabels: { fontSize: 11 } };

function scales(unit: string) {
  return {
    x: {
      scale: scaleUtc,
      axis: {
        ...axisText,
        ticks: { count: 6, format: (v: Date) => formatDay(v) },
      },
    },
    y: {
      scale: scaleLinear,
      nice: true,
      grid: true,
      axis: {
        ...axisText,
        ticks: { count: 4, format: (v: number) => formatValue(unit, v) },
      },
    },
  };
}

const token = (name: string) => `var(--color-${name})`;

export function ticketChart(wire: ChartWire) {
  const dots = dotsOf(wire);
  return defineChart({
    marks: [
      lineY(dots, {
        x: "merged",
        y: "rolling",
        stroke: token("chart-1"),
        strokeWidth: 2,
        strokeDasharray: "5 4",
      }),
      dot(dots, {
        x: "merged",
        y: "value",
        r: 4.5,
        fill: token("chart-1"),
        fillOpacity: 0.8,
      }),
    ],
    scales: scales(wire.unit),
    focus: "nearest",
    maxFocusDistance: 28,
    tooltip: {
      use: tooltip,
      sticky: false,
      format: (p) => {
        const d = p.datum as Dot;
        return `${d.ticket} ${d.title}\nMerged ${formatDay(d.merged)}\n${formatValue(wire.unit, d.value)}${d.href ? "\nClick to open the session" : ""}`;
      },
    },
  });
}

export function spendChart(wire: TicketWire, color: string) {
  const steps = stepsOf(wire);
  return defineChart({
    marks: [
      areaY(steps, { x: "at", y1: 0, y2: "tokens", fill: `url(#${AREA_ID})` }),
      lineY(steps, {
        x: "at",
        y: "tokens",
        stroke: token("chart-1"),
        strokeWidth: 2.25,
      }),
      dot(steps, { x: "at", y: "tokens", r: 3.5, fill: token("chart-1") }),
    ],
    gradients: [
      {
        id: AREA_ID,
        x1: 0,
        y1: 1,
        x2: 0,
        y2: 0,
        stops: gradientStops(color, 0.3),
      },
    ],
    scales: scales("tokens"),
    focus: "nearest-x",
    tooltip: {
      use: tooltip,
      sticky: false,
      format: (p) => {
        const d = p.datum as { at: Date; tokens: number };
        return `${formatDay(d.at)}\n${formatValue("tokens", d.tokens)} tokens so far`;
      },
    },
  });
}

export function weekChart(wire: ChartWire, color: string) {
  const rows = bucketsOf(wire);
  return defineChart({
    marks: [
      areaY(rows, { x: "week", y1: 0, y2: "value", fill: `url(#${AREA_ID})` }),
      ruleY([wire.range_median], {
        stroke: token("meta"),
        strokeDasharray: "4 4",
      }),
      lineY(rows, {
        x: "week",
        y: "value",
        stroke: token("chart-1"),
        strokeWidth: 2.25,
      }),
    ],
    gradients: [
      {
        id: AREA_ID,
        x1: 0,
        y1: 1,
        x2: 0,
        y2: 0,
        stops: gradientStops(color, 0.3),
      },
    ],
    scales: scales(wire.unit),
    focus: "nearest-x",
    tooltip: {
      use: tooltip,
      sticky: false,
      format: (p) => {
        const d = p.datum as Bucket;
        return `Week of ${formatDay(d.week)}\nMedian ${formatValue(wire.unit, d.value)} · ${d.n} tickets`;
      },
    },
  });
}

export type DailySpendWire = { unit: string; days: { start: string; value: number; usd: number }[] };

export function parseDailySpendWire(raw: unknown): DailySpendWire {
  if (!isRecord(raw) || !Array.isArray(raw.days) || typeof raw.unit !== "string") {
    throw new Error("spend response is malformed");
  }
  return raw as DailySpendWire;
}

export function dailySpendChart(wire: DailySpendWire) {
  const rows = wire.days.map((d) => ({ label: formatDay(new Date(d.start)), value: d.value, usd: d.usd }));
  return defineChart({
    marks: [barY(rows, { x: "label", y1: 0, y2: "value", fill: token("chart-1"), inset: 26 })],
    scales: { x: { scale: scaleBand, axis: axisText }, y: scales(wire.unit).y },
    focus: "nearest-x",
    tooltip: {
      use: tooltip,
      sticky: false,
      format: (p) => {
        const d = p.datum as (typeof rows)[number];
        if (wire.unit === "pct") {
          return `${d.label}\n${formatValue("pct", d.value)} of the week · ${formatValue("usd", d.usd)}`;
        }
        return `${d.label}\n${formatValue(wire.unit, d.value)} spent`;
      },
    },
  });
}

export type ReworkWire = {
  metric: "green" | "conflicted" | "pushes";
  weeks: { start: string; hit: number; miss: number }[];
  histogram: { start: string; median: number; n: number }[];
};

export type ReworkBar = { label: string; week: Date; total: number; hit: number; tip: string };

export function parseReworkWire(raw: unknown): ReworkWire {
  if (!isRecord(raw) || !Array.isArray(raw.weeks) || !Array.isArray(raw.histogram)) {
    throw new Error("rework response is malformed");
  }
  if (raw.metric !== "green" && raw.metric !== "conflicted" && raw.metric !== "pushes") {
    throw new Error("rework response is malformed");
  }
  return raw as ReworkWire;
}

const HIT_NOUN = { green: "green on the first push", conflicted: "refreshed without conflict", pushes: "" };

export function reworkBars(wire: ReworkWire): ReworkBar[] {
  if (wire.metric === "pushes") {
    return wire.histogram.map((b) => {
      const week = new Date(b.start);
      return {
        label: formatDay(week),
        week,
        total: b.median,
        hit: b.median,
        tip: `Week of ${formatDay(week)}\n${formatValue("pct", b.median)} needed three or more pushes · ${b.n} tickets`,
      };
    });
  }
  return wire.weeks.map((w) => {
    const week = new Date(w.start);
    const total = w.hit + w.miss;
    return {
      label: formatDay(week),
      week,
      total,
      hit: w.hit,
      tip: `Week of ${formatDay(week)}\n${w.hit} of ${total} tickets ${HIT_NOUN[wire.metric]}`,
    };
  });
}

export function reworkChart(wire: ReworkWire) {
  const bars = reworkBars(wire);
  const pct = wire.metric === "pushes";
  const bar = (y2: "total" | "hit", fill: string, opacity: number) =>
    barY(bars, { x: "label", y1: 0, y2, fill, fillOpacity: opacity, inset: 2 });
  return defineChart({
    marks: pct
      ? [bar("hit", token("chart-1"), 1)]
      : [bar("total", token("meta"), 0.35), bar("hit", token("chart-1"), 1)],
    scales: {
      x: { scale: scaleBand, axis: axisText },
      y: scales(pct ? "pct" : "tickets").y,
    },
    focus: "nearest-x",
    tooltip: { use: tooltip, sticky: false, format: (p) => (p.datum as ReworkBar).tip },
  });
}
