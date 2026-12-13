import type { Effort } from "../../packages/wire/src/plan.ts";
import { choiceOf, effortChoices, modelChoices } from "./choices.ts";
import type { CallGroup, LogDetail, LogItem, LogLine, ProseSpan } from "../../packages/wire/src/transcripts.ts";
import type {
  ChangedFile,
  ChangesPage,
  NeedsCard,
  PendingComment,
  Row,
  SessionPage,
  Stack,
  StackLink,
  TreeDir,
  SessionTurn,
  VerbButton,
} from "../../packages/wire/src/view.ts";
import type { DiffLine, Hunk } from "../../packages/wire/src/git.ts";
import { issueURL, sessionPath, stamp } from "./chrome.ts";
import type { Prototype } from "./prototype.ts";

type ToolRow = { verb: string; target: string; meta?: string; failed?: boolean };
type Item = { kind: "prose"; text: string } | { kind: "group"; summary: string; rows: ToolRow[] };
type ProtoHunk = { head: string; gap?: { label: string }; rows: { k: string; text: string; old: number | ""; new: number | "" }[] };
type ProtoFile = { id: string; path: string; protected?: string; hunks: ProtoHunk[]; a: number; d: number };
type ProtoDir = { name: string; dirs?: ProtoDir[]; files?: number[] };

const ref = "#212";
const self = sessionPath(ref);
const launched = new Date(Date.now() - 84 * 60_000).toISOString();

const line = (fields: Partial<LogLine>): LogLine => ({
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
  ...fields,
});

const spans = (text: string): ProseSpan[] =>
  text
    .split("`")
    .map((part, i) => ({ text: part, code: i % 2 === 1, strong: false }))
    .filter((s) => s.text);

const say = (text: string) => line({ kind: "say", shape: "say", blocks: [{ list: false, items: [spans(text)] }] });

const call = (r: ToolRow) =>
  line({ kind: "call", shape: "call", verb: r.verb, arg: r.target, result: r.meta ?? "", failed: r.failed ?? false });

const noGroup: CallGroup = { calls: 0, failed: 0, mix: "", lines: [] };

function logItem(it: Item): LogItem {
  if (it.kind === "prose") return { kind: "say", line: say(it.text), group: noGroup, folded: false, first_fail: false };
  const group: CallGroup = {
    calls: it.rows.length,
    failed: it.rows.filter((r) => r.failed).length,
    mix: it.summary,
    lines: it.rows.map(call),
  };
  return { kind: "calls", line: line({}), group, folded: true, first_fail: false };
}

const log = (items: Item[], final: string | null, wall: string): LogDetail => ({
  path: "",
  streaming: false,
  lines: 0,
  phase_count: 1,
  phases: [{ skill: "", note: "", at: "", items: items.map(logItem) }],
  stream_path: "",
  worked: { label: `Worked for ${wall}`, stats: "" },
  summary: { wall, turns: 0 },
  final: final === null ? null : say(final),
});

function stackLink(d: { glyph: string; word: string; title: string; ref: string }): StackLink {
  return { ref: d.ref, title: d.title, glyph: d.glyph, label: d.word, path: sessionPath(d.ref), metric: "", wave: 0, current: false };
}

function hunk(h: ProtoHunk): Hunk {
  const [, oldStart, oldLines, newStart, newLines, section] = /^@@ -(\d+),(\d+) \+(\d+),(\d+) @@ ?(.*)$/.exec(h.head) ?? [];
  const lines: DiffLine[] = h.rows.map((r) => ({
    Kind: r.k === "+" ? "added" : r.k === "-" ? "deleted" : "context",
    OldLine: r.old === "" ? 0 : r.old,
    NewLine: r.new === "" ? 0 : r.new,
    Text: r.text,
  }));
  return {
    Header: h.head.replace(/ @@ .*$/, " @@"),
    OldStart: Number(oldStart),
    OldLines: Number(oldLines),
    NewStart: Number(newStart),
    NewLines: Number(newLines),
    Section: section ?? "",
    Lines: lines,
  };
}

function changedFile(f: ProtoFile): ChangedFile {
  const added = f.hunks.every((h) => h.rows.every((r) => r.k === "+"));
  return {
    Path: f.path,
    OldPath: "",
    Kind: added ? "added" : "modified",
    Binary: false,
    Added: f.a,
    Deleted: f.d,
    Hunks: f.hunks.map(hunk),
    id: f.id,
    protected: f.protected ? { path: f.path, rule: f.protected, tier: "protected", added: f.a, deleted: f.d } : null,
    gaps: f.hunks.map((h) => ({ above: 0, below: 0, remaining: h.gap ? Number.parseInt(h.gap.label) : 0, can_expand_all: false })),
    diff_hash: "",
    bar: [],
  };
}

function walk(d: ProtoDir): number[] {
  return [...(d.dirs ?? []).flatMap(walk), ...(d.files ?? [])];
}

function treeDir(d: ProtoDir, parent: string, order: number[]): TreeDir {
  const path = parent ? `${parent}/${d.name}` : d.name;
  return {
    name: d.name,
    path,
    dirs: (d.dirs ?? []).map((c) => treeDir(c, path, order)),
    files: (d.files ?? []).map((i) => order.indexOf(i)),
  };
}

const checkWords = ["Passed", "Failed", "Running"];

function checkWord(word: string): string {
  if (!checkWords.includes(word)) throw new Error(`prototype check word ${word} is not one the server sends`);
  return word;
}

export function sessionViews(p: Prototype): Record<string, unknown> {
  const F = p.FIXTURE;
  const s = F.session;
  const state = F.states.needs;
  const files = F.diff.files as ProtoFile[];
  const url = issueURL(ref);
  const prurl = url.replace("/issues/", "/pull/");
  const efforts = (s.efforts as string[]).map((e) => e.toLowerCase()).filter((e): e is Effort => ["low", "medium", "high", "max"].includes(e));

  const checks = (F.checks.base as { glyph: string; word: string; name: string; attempt: string; time: string }[]).map((c) => ({
    word: checkWord(c.word),
    attempt_label: c.attempt,
    name: c.name,
    status: "completed",
    conclusion: c.glyph,
    details_url: "",
    started_at: "",
    completed_at: "",
    attempt: c.attempt === "Rerun" ? 2 : 1,
    elapsed: c.time,
    glyph: c.glyph,
  }));

  const verbs: Record<string, VerbButton["verb"]> = { rerun: "re-run", raisepr: "raise", disarm: "cancel" };
  const actions: VerbButton[] = (F.verbs.needs as string[])
    .filter((v) => v in verbs)
    .map((v) => {
      const t = F.verbTable[v];
      return {
        verb: verbs[v]!,
        label: t.label,
        key: t.key.toLowerCase(),
        section: t.section,
        available: !t.unavailable,
        why: t.why ?? "",
        confirm: t.confirm
          ? { title: t.confirm.title, body: t.confirm.body, risk: [{ label: t.confirm.risk[0], value: t.confirm.risk[1] }], action: t.confirm.action }
          : null,
        pending: false,
      };
    });

  const row = {
    url,
    ref,
    repo: s.repo,
    feature: s.feature,
    project: "command-center",
    title: s.title,
    state: "needs_you",
    stage: "working",
    step: "",
    reason: "",
    label: state.word,
    detail: "",
    updated: { stamp },
    in_stage: null,
    in_stage_age: "",
    last: "",
    question: "",
    glyph: state.glyph,
    alive: false,
    verbs: actions.map((a) => a.verb),
    branch: s.branch,
    blocked_by: [],
    pending_verbs: [],
    intent: null,
    queued: false,
    base: F.diff.base,
    stack_depth: 0,
    merge_order: 0,
    refusal: "",
    blocking: [],
    locked_behind: 0,
    after: [],
    unlocks: [],
    worktree: s.worktree,
    pr_number: s.pr.number,
    pr_url: prurl,
    pr_state: s.pr.state,
    pgid: "",
    elapsed: "",
    started: "",
    spend_tokens: 0,
    checks_passed: checks.filter((c) => c.conclusion === "done").length,
    checks_total: checks.length,
    checks,
    red_checks: [],
    spend_pct_week: 0,
    cost: "",
    protected: [],
    launchable: false,
    selectable: false,
    armed: false,
    feature_title: s.feature,
    buttons: actions,
    session_path: self,
  } satisfies Row;

  const k = F.stack;
  const stack = {
    blockers: k.blockers.map(stackLink),
    unlocks: k.unlocks.map(stackLink),
    feature: k.feature,
    project: { name: "command-center" },
    merged: k.merged,
    total: k.total,
    merged_percent: k.pct,
    graph_path: "/f/talk",
    board_path: "/f/talk/board",
    in_flight: k.inFlight.map(stackLink),
    folds: [],
  } satisfies Stack;

  const r1 = F.run1;
  const r2 = F.run2;
  const turns: SessionTurn[] = [
    {
      run: r1.label,
      you: "",
      you_at: "",
      log: log(r1.items, r1.final, r1.duration),
      ask: "",
      result: {
        run_id: 1,
        glyph: "done",
        word: "Done",
        worked: `Worked for ${r1.duration}`,
        stats: [r1.toolCalls, r1.cost],
        prurl,
        pr_label: `#${s.pr.number}`,
        diffstat: { added: files.reduce((n, f) => n + f.a, 0), deleted: files.reduce((n, f) => n + f.d, 0) },
      },
    },
    { run: r2.label, you: F.followUp.text, you_at: launched, log: log(r2.items, null, r2.card.duration), ask: r2.endings.needs[0].text, result: null },
  ];

  const c = F.cards.needs;
  const card = {
    tone: "attention",
    word: c.word,
    title: c.title,
    why: c.why,
    actions: (c.actions as { label: string; primary?: boolean }[]).map((a) => ({
      label: a.label,
      verb: "",
      path: "",
      primary: a.primary ?? false,
    })),
  } satisfies NeedsCard;

  const page = (review: boolean) =>
    ({
      row,
      stack,
      ref,
      prompt: { text: F.prompt.text, lead: "", kept: true, at: launched },
      turns,
      raw: false,
      raw_log: { filter: { type: "", query: "" }, types: [], lines: [], total: 0 },
      transcript_path: self,
      raw_path: `${self}?log=raw`,
      changes_path: `${self}/changes`,
      review_files: files.length,
      insights_path: `${self}?log=insights`,
      insights_on: false,
      insights: {
        figures: (s.stats as { label: string; value: string }[]).map((x) => ({ label: x.label, value: x.value })),
        chart_src: "",
        spent: false,
        tools: (F.tools as { name: string; count: string; pct: number }[]).map((t) => ({
          name: t.name,
          calls: Number(t.count),
          pct: t.pct,
        })),
        tool_calls: (F.tools as { count: string }[]).reduce((n, t) => n + Number(t.count), 0),
        stages: [],
        stage_times: (F.stages as { name: string; time: string }[]).map((t) => ({ name: t.name, time: t.time })),
        runs: (
          F.runs as { run: string; glyph: string; step: string; start: string; duration: string; tokens: string; calls: string; outcome: string }[]
        ).map(
          (r, i) => ({
            id: i + 1,
            run_group: r.run,
            glyph: r.glyph === "live" ? state.glyph : r.glyph,
            step: r.step,
            start: r.start,
            duration: r.duration,
            tokens: r.tokens,
            cost: "",
            outcome: r.outcome,
            tool_calls: Number(r.calls),
            mix: "",
            log_expired: false,
          }),
        ),
      },
      actions,
      card,
      review,
      prurl,
      week_share: (s.stats as { label: string; sub?: string }[]).find((x) => x.label === "Cost")?.sub ?? "",
      settled: null,
      pending_messages: [],
      model: choiceOf(s.model).value,
      models: modelChoices(s.models),
      efforts: effortChoices(s.efforts),
      effort: "high",
      launched: { stamp: launched },
      steps: [],
      selected: null,
      empty: false,
      agent_running: false,
      awaiting_input: true,
      copy: {
        you_meta: "You",
        queued_meta: F.composer.queuedHint,
        empty_log: "Nothing to show yet: no run has written a log.",
        composer_placeholder: F.composer.placeholder,
        composer_label: "reply",
        send_label: "Reply",
        pending_note: "queued: the loop acts on its next tick.",
      },
      follow_up: true,
      fix_ci: false,
      fix_ci_prompt: "",
      has_log: true,
      worked: { label: "", stats: "" },
      machine: p.ORCA.machine,
      protected_links: (F.protected as { path: string; rule: string }[]).map((x) => {
        const f = files.find((file) => file.path === x.path);
        return { path: x.path, rule: x.rule, tier: "protected", added: f?.a ?? 0, deleted: f?.d ?? 0, href: "" };
      }),
    }) satisfies SessionPage;

  const d = F.diff;
  const tree = d.tree as ProtoDir[];
  const order = tree.flatMap(walk);
  const comments: Record<string, PendingComment[]> = {};
  for (const cm of d.comments as { id: number; file: string; line: number; text: string }[]) {
    const path = files.find((f) => f.id === cm.file)!.path;
    (comments[path] ??= []).push({ id: cm.id, tip: d.tip, path, line: cm.line, side: "new", hunk: "", body: cm.text });
  }

  const changes = {
    ticket: url,
    base: d.base,
    tip: d.tip,
    state: "needs_you",
    pr: prurl,
    files: order.map((i) => changedFile(files[i]!)),
    added: files.reduce((n, f) => n + f.a, 0),
    deleted: files.reduce((n, f) => n + f.d, 0),
    comments,
    can_follow_up: true,
    can_raise: false,
    session_path: self,
    branch: s.branch,
    tree: { name: "", path: "", dirs: tree.map((t) => treeDir(t, "", order)), files: [] },
    reason: "",
    request: {
      session_path: self,
      tip: d.tip,
      note: "",
      prompt: { Message: "", Comments: d.comments.length, Attachment: F.request.attachment, Resume: null, AskPath: "" },
      preview: { before: F.request.before, note: "", after: F.request.after },
      comments: Object.values(comments).flat(),
      attachment: F.request.attachment,
      models: s.models,
      model: s.model,
      efforts,
      effort: "high",
      can_send: false,
      why: F.request.why,
    },
  } satisfies ChangesPage;

  return {
    [self]: page(false),
    [`${self}?review=1`]: page(true),
    [`${self}/changes`]: changes,
    [`${self}/changes/request?note=`]: changes.request,
  };
}
