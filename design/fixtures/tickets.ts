import type { Verb } from "../../packages/wire/src/plan.ts";
import type { Board, Confirm, FilterTab, Row, Section, VerbButton } from "../../packages/wire/src/view.ts";
import { chrome, issueURL, sessionPath, stamp } from "./chrome.ts";
import { type Prototype, scope } from "./prototype.ts";

export function blankRow(ref: string): Row {
  return {
    url: issueURL(ref),
    ref,
    repo: "",
    feature: "",
    project: "",
    title: "",
    state: "unknown",
    stage: "",
    step: "",
    reason: "",
    label: "",
    detail: "",
    updated: { stamp },
    in_stage: null,
    in_stage_age: "",
    last: "",
    question: "",
    glyph: "",
    alive: false,
    verbs: [],
    branch: "",
    blocked_by: [],
    pending_verbs: [],
    intent: null,
    queued: false,
    base: "",
    stack_depth: 0,
    merge_order: 0,
    refusal: "",
    blocking: [],
    locked_behind: 0,
    after: [],
    unlocks: [],
    worktree: "",
    pr_number: 0,
    pr_url: "",
    pr_state: "",
    pgid: "",
    elapsed: "",
    started: "",
    spend_tokens: 0,
    checks_passed: 0,
    checks_total: 0,
    checks: [],
    red_checks: [],
    spend_pct_week: 0,
    cost: "",
    protected: [],
    launchable: false,
    selectable: false,
    armed: false,
    feature_title: "",
    buttons: [],
    session_path: sessionPath(ref),
  };
}

type ProtoVerb = { label: string; confirm?: { title: string; body: string; risk: [string, string]; action: string } };

type ProtoTicket = {
  project: string;
  feature: string;
  featureTitle: string;
  repo: string;
  ref: string;
  title: string;
  tab: string;
  glyph: string;
  word: string;
  reason: string;
  age: string;
  pr: string;
  spin?: boolean;
  select?: string;
  verbs: ProtoVerb[];
};

const verbOf: Record<string, Verb> = {
  Kill: "kill",
  Arm: "launch",
  Launch: "launch",
  Disarm: "cancel",
  "Remove worktree": "remove-worktree",
  Resolve: "resolve",
  Refresh: "refresh",
  "Re-run": "re-run",
  "Re-run checks": "re-run",
};

const sectionKey: Record<string, string> = {
  all: "",
  needs: "needs-you",
  running: "in-progress",
  ready: "ready",
  blocked: "blocked",
  merged: "done",
};

function button(v: ProtoVerb): VerbButton {
  const confirm: Confirm | null = v.confirm
    ? { title: v.confirm.title, body: v.confirm.body, risk: [{ label: v.confirm.risk[0], value: v.confirm.risk[1] }], action: v.confirm.action }
    : null;
  return { verb: verbOf[v.label] ?? "", label: v.label, key: "", section: "", available: true, why: "", confirm, pending: false };
}

function ticketRow(t: ProtoTicket): Row {
  return {
    ...blankRow(t.ref),
    repo: t.repo,
    feature: t.feature,
    project: t.project,
    title: t.title,
    label: t.word,
    detail: t.reason,
    in_stage_age: t.age,
    glyph: t.glyph,
    alive: !!t.spin,
    pr_number: t.pr ? Number(t.pr.slice(1)) : 0,
    pr_url: t.pr ? `https://github.com/${t.repo}/pull/${t.pr.slice(1)}` : "",
    pr_state: "",
    selectable: !!t.select,
    feature_title: t.featureTitle,
    buttons: t.verbs.map(button),
  } satisfies Row;
}

export function ticketsViews(p: Prototype): Record<string, unknown> {
  const v = p.VIEW.tickets!;
  const tickets = (v.tickets as ProtoTicket[]).filter((t) => t.project === scope);
  const tabs = v.tabs as { id: string; label: string; glyph?: string }[];
  const count = (id: string) => Number(v.counts[id][scope]);
  const open = tickets.filter((t) => t.tab !== "merged");

  const sections: Section[] = tabs
    .filter((tab) => tab.id !== "all")
    .map((tab) => ({
      key: sectionKey[tab.id] ?? "",
      glyph: tab.glyph ?? "",
      stat: "",
      title: tab.label,
      rows: tickets.filter((t) => t.tab === tab.id).map(ticketRow),
      empty: "",
    }));

  const filterTabs: FilterTab[] = tabs.map((tab) => ({
    key: sectionKey[tab.id] ?? "",
    title: tab.label,
    path: tab.id === "all" ? "/tickets" : `/tickets?filter=${sectionKey[tab.id]}`,
    count: count(tab.id),
    current: tab.id === "all",
  }));

  const features = new Set(open.map((t) => t.feature)).size;
  const board = {
    ...chrome(p, "/tickets", v.title),
    groups: [],
    sections,
    tabs: filterTabs,
    context: "",
    board_path: "/tickets",
    board_poll_seconds: 0,
    launched: null,
    ticket_count: count("all"),
    open_count: open.length,
    feature_count: new Set(open.map((t) => t.feature)).size,
    project_count: 1,
    wave_count: 0,
    launch_count: 0,
    preview: { summary: "", button: "", slots: { label: "", pct: 0, value: "", note: "", warn: false }, usage: { label: "", pct: 0, value: "", note: "", warn: false }, warn: "", picks: [], then: [] },
    waves: [],
    sub: v.sub[scope],
    copy: {
      title: v.title,
      subtitle: `${open.length} open across ${features} ${features === 1 ? "feature" : "features"}`,
      search_placeholder: "Filter by title, ref, feature or repo",
      group_label: "Group by",
      empty_text: "No tickets match this view.",
      select_all: "Select all",
      clear_selection: "Clear",
    },
    pct: 0,
    columns: [],
    facts: [],
    recent: [],
    features: [],
    wave_line: "",
    empty: null,
    done: null,
    done_link: null,
  } satisfies Board;

  return { "/tickets": board };
}
