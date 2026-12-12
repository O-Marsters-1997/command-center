import capture from "../../apps/web/src/api/preview/fixtures.json";
import type { LogItem, LogLine, ProseSpan } from "../../packages/wire/src/transcripts.ts";
import type { NeedsCard, Rail, RailRow, SessionPage, StackLink, Turn } from "../../packages/wire/src/view.ts";
import { VerbFollowUp, VerbReRun, type GlyphWord, type Verb } from "../../packages/wire/src/plan.ts";
import { loadPrototype } from "./prototype.ts";

const route = "/s/acme/api/1";
const railKey = `/rail?current=${encodeURIComponent(route)}`;

type Loose = Record<string, any>;

const { FIXTURE: F, SHELL } = loadPrototype();
const views = capture.views as Record<string, unknown>;
const base = views[route] as SessionPage;
const baseRail = views[railKey] as Rail;

const blank: LogLine = {
  kind: "",
  shape: "",
  blocks: [],
  verb: "",
  arg: "",
  href: "",
  result: "",
  failed: false,
  output: "",
  diff: [],
  added: 0,
  removed: 0,
  anchor: false,
  call_id: "",
  replace: false,
  record: "",
  checks: [],
};

const spans = (text: string): ProseSpan[] =>
  text.split("`").map((t, i) => ({ text: t, code: i % 2 === 1, strong: false }));

const say = (text: string): LogLine => ({ ...blank, kind: "say", shape: "say", blocks: [{ list: false, items: [spans(text)] }] });

const call = (row: Loose): LogLine => ({
  ...blank,
  kind: "tool",
  shape: "call",
  verb: row.verb,
  arg: row.target,
  result: row.meta ?? "",
  failed: Boolean(row.failed),
});

const item = (it: Loose): LogItem =>
  it.kind === "prose"
    ? { kind: "say", line: say(it.text), group: { calls: 0, failed: 0, mix: "", lines: [] }, folded: false, first_fail: false }
    : {
        kind: "calls",
        line: blank,
        group: {
          calls: it.rows.length,
          failed: it.rows.filter((r: Loose) => r.failed).length,
          mix: it.summary,
          lines: it.rows.map(call),
        },
        folded: true,
        first_fail: false,
      };

const prURL = `https://github.com/acme/api/pull/${F.session.pr.number}`;

const turn = (run: Loose, you: string, items: Loose[], final: string, card: Loose | null): Turn => ({
  run: run.label,
  you,
  ask: "",
  log: {
    ...base.turns[0].log,
    phases: [{ skill: "", note: "", at: "", items: items.map(item) }],
    final: final ? say(final) : null,
  },
  result: card && {
    run_id: Number(run.label.split(" ")[1]),
    glyph: "done",
    word: "Done",
    summary: [card.duration, card.files, card.toolCalls, card.cost, card.ci].join(" · "),
    prurl: prURL,
    pr_label: `#${F.session.pr.number}`,
  },
});

const link = (l: Loose): StackLink => ({
  ref: l.ref,
  title: l.title,
  glyph: l.glyph,
  label: l.word,
  path: "",
  metric: "",
  wave: 0,
  current: false,
});

const cardVerb: Record<string, Verb> = { reply: VerbFollowUp, rerun: VerbReRun };

const needs = F.cards.needs;
const card: NeedsCard = {
  tone: "attention",
  word: needs.word,
  title: needs.title,
  why: needs.why,
  actions: needs.actions.map((a: Loose) => ({ label: a.label, verb: cardVerb[a.act] ?? "", path: "", primary: Boolean(a.primary) })),
};

const session: SessionPage = {
  ...base,
  row: {
    ...base.row,
    ref: F.session.ref,
    title: F.session.title,
    feature: F.session.feature,
    repo: F.session.repo,
    branch: F.session.branch,
    worktree: F.session.worktree,
    glyph: F.states.needs.glyph,
    label: F.states.needs.word,
    pr_number: F.session.pr.number,
    pr_url: prURL,
  },
  ref: F.session.ref,
  prompt: { text: F.prompt.text, lead: F.prompt.text, kept: true },
  turns: [
    turn(F.run1, "", F.run1.items, F.run1.final, F.run1),
    turn(F.run2, F.followUp.text, [...F.run2.items, ...F.run2.endings.needs], "", null),
  ],
  stack: {
    ...base.stack,
    feature: F.stack.feature,
    project: { name: F.session.repo },
    merged: F.stack.merged,
    total: F.stack.total,
    merged_percent: F.stack.pct,
    blockers: F.stack.blockers.map(link),
    unlocks: F.stack.unlocks.map(link),
    in_flight: F.stack.inFlight.map(link),
  },
  insights: {
    ...base.insights,
    figures: F.session.stats.map((s: Loose) => ({ label: s.label, value: s.value })),
    tools: F.tools.map((t: Loose) => ({ name: t.name, calls: Number(t.count), pct: t.pct })),
    stages: F.stages.map((s: Loose, i: number) => ({ label: s.name, hue: "setup", tokens: s.time, pct: "", width: "25.00", top: i === 0 })),
    runs: F.runs.map((r: Loose, i: number) => ({
      id: i + 1,
      step: r.step,
      start: r.start,
      duration: r.duration,
      tokens: r.tokens,
      cost: "",
      outcome: r.outcome,
      tool_calls: Number(r.calls),
      mix: "",
      log_expired: false,
    })),
  },
  card,
  awaiting_input: true,
  prurl: prURL,
  settled: null,
  model: F.session.model,
  models: F.session.models,
  protected_links: F.protected.map((p: Loose) => ({ path: p.path, rule: p.rule })),
};

const scope = SHELL.defaultScope as string;
const railGroupKey: Record<string, string> = { needs: "needs_you", running: "running", queued: "queued", done: "done" };
const railRow = (r: Loose, glyph: GlyphWord, current: boolean): RailRow => ({
  url: "",
  path: current ? route : "",
  ref: `#${r.id.replace(/\D/g, "")}`,
  title: r.title,
  feature: r.feature,
  glyph: r.glyph ?? glyph,
  trail: r.trail.text ?? "",
  current,
});

const rail: Rail = {
  ...baseRail,
  nav: {
    ...baseRail.nav,
    scope,
    running: SHELL.scopes.find((s: Loose) => s.id === scope).running,
    unscoped: false,
    items: SHELL.nav.map((n: Loose) => ({
      label: n.label,
      path: "",
      key: n.key.toLowerCase(),
      icon: n.icon,
      badge: n.badge?.[scope] ?? n.warn ?? "",
      warn: Boolean(n.warn),
      current: false,
    })),
    foot: SHELL.foot.map((n: Loose) => ({ label: n.label, path: "", key: n.key.toLowerCase(), icon: n.icon, badge: n.aside ?? "", warn: false, current: false })),
    scopes: SHELL.scopes.map((s: Loose) => ({
      label: s.name,
      kind: s.id === "all" ? "all" : "project",
      value: s.id === "all" ? "" : s.id,
      path: "",
      key: s.key,
      running: s.running,
      current: s.id === scope,
    })),
  },
  groups: SHELL.rail.groups.map((g: Loose) => {
    const rows = g.rows.filter((r: Loose) => r.project === scope).map((r: Loose) => railRow(r, g.glyph, false));
    if (g.key === "needs") rows.unshift(railRow({ ...SHELL.rail.current, trail: { text: "" } }, g.glyph, true));
    return {
      key: railGroupKey[g.key],
      title: g.word,
      count: g.key === "done" ? String(SHELL.rail.doneCount[scope]) : String(rows.length),
      open: !g.collapsed,
      rows,
      see_all: "",
    };
  }),
  limits: SHELL.limits.map((l: Loose) => ({ ...l, warn: false })),
};

export const sessionViews: Record<string, unknown> = { [route]: session, [railKey]: rail };
