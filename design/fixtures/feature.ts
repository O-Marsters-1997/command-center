import type { GlyphWord } from "../../packages/wire/src/plan.ts";
import { choiceOf, effortChoices, modelChoices } from "./choices.ts";
import type {
  Board,
  Candidate,
  FeatureEvent,
  FeatureProgress,
  LaunchModal,
  LaunchPreviewView,
  Row,
  Section,
  WaveView,
} from "../../packages/wire/src/view.ts";
import { chrome, issueURL, sessionPath, stamp } from "./chrome.ts";
import { type Prototype, scope } from "./prototype.ts";

type Ticket = {
  ref: string;
  title: string;
  repo: string;
  glyph: string;
  word: string;
  col: string;
  line: string;
  reason: string;
  spin?: boolean;
  armed?: boolean;
  launch?: string;
  pr?: { num: string };
  checks?: [string, string, string, string][];
  blockedBy?: string[];
  unlocks?: string[];
};

type Feature = {
  id: string;
  project: string;
  title: string;
  sub: string;
  pct: number;
  facts: string;
  summary: [string, string][];
  waves: { name: string; glyph: string; word: string; line: string; note: string; tickets: string[] }[];
  tickets: Record<string, Ticket>;
  recent: [string, string, string][];
  launch: { summary?: string; button?: string; slots?: { line: string; pct: number; note: string }; preview?: [string, string][]; flight: [string, string][] };
};

const sectionKeys: Record<string, string> = {
  needs: "needs-you",
  running: "in-progress",
  ready: "ready",
  blocked: "blocked",
  done: "done",
};

const stages: Record<string, Row["stage"]> = {
  needs: "review",
  running: "working",
  ready: "ready",
  blocked: "blocked",
  done: "merged",
};

const states: Record<string, Row["state"]> = {
  needs: "needs_you",
  running: "running",
  ready: "ready",
  blocked: "blocked",
  done: "merged",
};

function glyphOf(glyph: string, col: string): GlyphWord {
  if (glyph !== "queued") return glyph;
  return col === "ready" ? "ready" : "blocked";
}

function before(text: string): string {
  const [, n, unit] = text.match(/(\d+)([mh])/) ?? [];
  if (!n) return stamp;
  return new Date(Date.parse(stamp) - Number(n) * (unit === "h" ? 3_600_000 : 60_000)).toISOString();
}

function row(f: Feature, id: string): Row {
  const t = f.tickets[id]!;
  const ref = (b: string) => f.tickets[b]!.ref;
  const blockers = (t.blockedBy ?? []).map((b) => issueURL(ref(b)));
  const pickable = Boolean(t.launch) && !t.armed;
  return {
    url: issueURL(t.ref),
    ref: t.ref,
    repo: t.repo,
    feature: f.id,
    project: f.project,
    title: t.title,
    state: states[t.col] ?? "unknown",
    stage: stages[t.col] ?? "",
    step: "",
    reason: t.reason,
    label: t.word,
    detail: t.line,
    updated: { stamp },
    in_stage: null,
    in_stage_age: "",
    last: "",
    question: "",
    glyph: glyphOf(t.glyph, t.col),
    alive: t.spin ?? false,
    verbs: [],
    branch: "",
    blocked_by: blockers,
    pending_verbs: [],
    intent: null,
    queued: false,
    base: "origin/main",
    stack_depth: 0,
    merge_order: 0,
    refusal: "",
    blocking: blockers,
    locked_behind: 0,
    after: (t.blockedBy ?? []).map(ref),
    unlocks: (t.unlocks ?? []).map((u) => issueURL(ref(u))),
    worktree: "",
    pr_number: t.pr ? Number(t.pr.num.slice(1)) : 0,
    pr_url: "",
    pr_state: "",
    pgid: "",
    elapsed: "",
    started: "",
    spend_tokens: 0,
    checks_passed: (t.checks ?? []).filter(([g]) => g === "done").length,
    checks_total: (t.checks ?? []).length,
    checks: [],
    red_checks: [],
    spend_pct_week: 0,
    cost: "",
    protected: [],
    launchable: pickable,
    selectable: pickable,
    armed: t.armed ?? false,
    feature_title: f.title,
    buttons: [],
    session_path: sessionPath(t.ref),
  } satisfies Row;
}

function preview(p: Prototype, f: Feature): LaunchPreviewView {
  const usage = p.VIEW.feature!.usage.normal as { label: string; value: string; pct: number; sub: string };
  const slots = f.launch.slots;
  return {
    summary: f.launch.summary ?? "",
    button: f.launch.button ?? "",
    slots: { label: "Slots", pct: slots?.pct ?? 0, value: slots?.line ?? "", note: slots?.note ?? "", warn: false },
    usage: { label: usage.label, pct: usage.pct, value: usage.value, note: usage.sub, warn: false },
    warn: "",
    picks: [],
    then: (f.launch.preview ?? []).map(([label, value]) => ({ label, value })),
  };
}

function board(p: Prototype, f: Feature): Board {
  const D = p.VIEW.feature!;
  const order = f.waves.flatMap((w) => w.tickets);
  const rows = order.map((id) => row(f, id));
  const sections = (D.board as { key: string; glyph: string; word: string; empty: string }[]).map(
    (c) =>
      ({
        key: sectionKeys[c.key] ?? "",
        glyph: glyphOf(c.glyph, c.key),
        stat: f.summary.find(([, text]) => text.includes(c.word.toLowerCase()))?.[1].replace(/^\d+ /, "") ?? c.word.toLowerCase(),
        title: c.word,
        rows: order.filter((id) => f.tickets[id]!.col === c.key).map((id) => row(f, id)),
        empty: c.empty,
      }) satisfies Section,
  );
  const waves = f.waves.map(
    (w) =>
      ({
        name: w.name,
        glyph: glyphOf(w.glyph, "blocked"),
        word: w.word,
        line: w.line,
        note: w.note,
        tickets: w.tickets.map((id) => row(f, id)),
      }) satisfies WaveView,
  );
  const recent = f.recent.map(([glyph, text, time]) => ({ glyph, text, at: { stamp: before(time) } }) satisfies FeatureEvent);
  const features = (D.list as { id: string; project: string; title: string; line: string }[])
    .filter((x) => x.project === scope)
    .map(
      (x) =>
        ({
          name: x.title,
          path: `/f/${x.id}`,
          line: x.line,
          pct: (D.features[x.id] as Feature).pct,
          running: "",
        }) satisfies FeatureProgress,
    );
  return {
    ...chrome(p, `/f/${f.id}`, f.title),
    feature_scope: f.title,
    copy: { title: "", subtitle: "", search_placeholder: "", group_label: "", empty_text: "", select_all: "", clear_selection: "" },
    groups: [{ root: null, children: rows }],
    sections,
    columns: sections,
    tabs: [],
    context: "feature",
    board_path: `/f/${f.id}/board`,
    board_poll_seconds: 0,
    launched: { stamp: before(f.facts) },
    ticket_count: order.length,
    open_count: rows.filter((r) => r.stage !== "merged").length,
    feature_count: 0,
    project_count: 0,
    wave_count: f.waves.length,
    launch_count: rows.filter((r) => r.launchable).length,
    preview: preview(p, f),
    waves,
    sub: f.sub,
    pct: f.pct,
    facts: [{ label: "Spent", value: f.facts.match(/\$[\d.]+/)?.[0] ?? "" }],
    recent,
    features,
    wave_line: "",
    empty: null,
    done: null,
    done_link: null,
  } satisfies Board;
}

function candidates(p: Prototype, f: Feature): LaunchModal {
  const D = p.VIEW.feature!;
  const candidate = (id: string, label: string): Candidate => {
    const t = f.tickets[id]!;
    return {
      url: issueURL(t.ref),
      ref: t.ref,
      title: t.title,
      repo: t.repo,
      feature: f.id,
      label,
      reason: t.reason,
      base: D.defaults.base,
      base_verdict: "",
      prompt_hash: "",
      meta: label === "on unlock" ? t.line : t.repo,
      blocked_by: (t.blockedBy ?? []).map((b) => issueURL(f.tickets[b]!.ref)),
    };
  };
  const launchable = f.waves.flatMap((w) => w.tickets).filter((id) => f.tickets[id]!.launch && !f.tickets[id]!.armed);
  return {
    feature: f.id,
    title: f.title,
    sections: [
      { label: "now", ...D.launchNow },
      { label: "on unlock", ...D.launchArm },
    ],
    flight_title: D.flightTitle,
    project: { name: f.project },
    feature_query: "",
    ticket_query: "",
    pending: false,
    refused: "",
    empty: launchable.length === 0,
    models: modelChoices(D.models),
    default_model: choiceOf(D.defaults.model).value,
    efforts: effortChoices(D.efforts),
    workflows: [],
    workflow: "",
    candidates: [
      ...launchable.map((id) => candidate(id, f.tickets[id]!.launch === "now" ? "now" : "on unlock")),
      ...f.launch.flight.map(([id, why]) => candidate(id, why)),
    ],
  } satisfies LaunchModal;
}

export function featureViews(p: Prototype): Record<string, unknown> {
  const f = p.VIEW.feature!.features.talk as Feature;
  return {
    "/f/talk": board(p, f),
    "/launch/candidates?feature=talk": candidates(p, f),
    "/launch/preview": preview(p, f),
  };
}
