import type { GlyphWord } from "@cc/wire/plan.ts";

interface Card {
  glyph: GlyphWord;
  label: string;
  detail: string;
  after: string[] | null;
  pr_number: number;
  checks_passed: number;
  checks_total: number;
}

export function subline(row: Card): string {
  if (row.glyph === "blocked" && row.after?.length) return `after ${row.after.join(", ")}`;
  if (!row.pr_number) return row.detail || row.label;
  const checks = row.checks_total ? ` · ${row.checks_passed}/${row.checks_total} checks` : "";
  return `PR #${row.pr_number}${checks}`;
}
