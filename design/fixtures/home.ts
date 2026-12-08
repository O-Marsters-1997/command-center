import type { Action, Home } from "../../packages/wire/src/view.ts";
import { verb } from "./activity.ts";
import { chrome, sessionPath, stamp } from "./chrome.ts";
import { type Prototype, scope, scoped } from "./prototype.ts";

type ProtoAction = { label: string; verb?: string };

const inScope = (x: { project: string }) => x.project === scope;

function actions(list: ProtoAction[], primary: boolean): Action[] {
  return list.map((a, i) => ({ label: a.label, verb: verb(a.verb ?? ""), path: "", primary: primary && i === 0 }));
}

function featurePath(p: Prototype, title: string): string {
  const id = Object.entries(p.VIEW.feature!.features).find(([, f]) => (f as { title: string }).title === title)?.[0];
  return id ? `/f/${id}` : "";
}

export function homeViews(p: Prototype): Record<string, unknown> {
  const V = p.VIEW.home!;
  const home = {
    ...chrome(p, "/", V.title),
    sub: scoped(V.sub),
    needs: V.needs
      .filter(inScope)
      .map((n: { ref: string; glyph: string; word: string; title: string; reason: string; meta: string[]; actions: ProtoAction[] }, i: number) => ({
        ref: n.ref,
        path: sessionPath(n.ref),
        glyph: n.glyph,
        word: n.word,
        title: n.title,
        reason: n.reason,
        meta: n.meta,
        actions: actions(n.actions, i === 0),
      })),
    running: V.running.filter(inScope).map((r: { ref: string; title: string; tail: string; elapsed: string; cost: string }) => ({
      ref: r.ref,
      path: sessionPath(r.ref),
      title: r.title,
      tail: r.tail,
      elapsed: r.elapsed,
      cost: r.cost,
    })),
    next: V.next
      .filter(inScope)
      .map((n: { ref: string; title: string; glyph: string; word: string; detail: string; actions: ProtoAction[] }) => ({
        ref: n.ref,
        path: sessionPath(n.ref),
        title: n.title,
        glyph: n.glyph,
        word: n.word,
        detail: n.detail,
        actions: actions(n.actions, false),
      })),
    usage: {
      spend: [{ label: V.usage.spend.label, value: V.usage.spend.value }],
      limits: V.usage.rows.map((r: { label: string; pct: number; value: string; sub: string }) => ({
        label: r.label,
        pct: r.pct,
        value: r.value,
        reset: r.sub,
        warn: r.pct >= 80,
      })),
    },
    features: V.features.filter(inScope).map((f: { title: string; line: string; pct: number; running: string }) => ({
      name: f.title,
      path: featurePath(p, f.title),
      line: f.line,
      pct: f.pct,
      running: f.running,
    })),
    recap: {
      title: "Recently merged",
      meta: "",
      since: "",
      rows: V.merged.filter(inScope).map((m: { ref: string; title: string; meta: string }) => ({
        ref: m.ref,
        path: sessionPath(m.ref),
        title: m.title,
        glyph: "done",
        outcome: "Merged",
        facts: m.meta,
        feature_title: "",
        repo: "",
        cost: "",
        age: { stamp },
      })),
      done_line: "",
      done_path: "",
      insights_path: "",
    },
    console: null,
    empty: V.empty,
  } satisfies Home;
  return { "/home": home };
}
