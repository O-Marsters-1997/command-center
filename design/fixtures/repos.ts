import type { GlyphWord } from "../../packages/wire/src/plan.ts";
import type { RepoGroup, RepoRow, ReposPage } from "../../packages/wire/src/view.ts";
import { type Prototype, scope } from "./prototype.ts";

type Loose = Record<string, any>;

const actions: Record<string, string> = { tracked: "refresh", refused: "recheck" };
const actionLabels: Record<string, string> = { refresh: "Refresh", recheck: "Check again" };

function row(r: Loose): RepoRow {
  const kpi = (label: string) => Number(r.kpis.find((k: Loose) => k.label === label)?.value ?? 0);
  const verb = actions[r.state];
  return {
    full_name: r.name,
    tracked: true,
    path: `/repos/${r.name}`,
    refused_branch: "",
    project: r.project,
    glyph: r.glyph as GlyphWord,
    status: r.status,
    open_tickets: kpi("Open tickets"),
    count: r.counts,
    base: "",
    worktrees: kpi("Worktrees"),
    synced: r.sync,
    badge: r.word,
    action: verb ? { label: actionLabels[verb]!, path: `/api/repos/${r.name}/${verb}`, queued: false } : null,
    steps: r.checks.map((c: Loose) => ({ label: c.label, glyph: c.glyph as GlyphWord, meta: c.detail })),
    offers: [],
  };
}

export function reposViews(p: Prototype): Record<string, unknown> {
  const V = p.VIEW.projects!;
  const groups: RepoGroup[] = V.projects
    .filter((g: Loose) => g.id === scope)
    .map((g: Loose) => {
      const [count, tickets, running] = (g.line.match(/\d+/g) ?? []).map(Number);
      return {
        scope: { label: g.name, kind: "project", value: g.id, path: `/repos?project=${g.id}` },
        anchor: `pj-${g.id}`,
        count: count ?? 0,
        tickets: tickets ?? 0,
        running: running ?? 0,
        rows: g.repos.map((n: string) => row(V.repos[n])),
      };
    });

  const page = {
    groups,
    shipped: { on: false, hidden: 0, path: "" },
    projects: V.projects.map((g: Loose) => ({ name: g.name })),
    new_project: { repos: Object.keys(V.repos) },
    summary: V.sub[scope],
    last_import_error: null,
    empty: null,
  } satisfies ReposPage;

  return { "/repos": page };
}
