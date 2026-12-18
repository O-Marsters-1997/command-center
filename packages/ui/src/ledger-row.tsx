import type { LedgerRow as LedgerRowView } from "@cc/wire/view.ts";
import { SpendFigure } from "./spend-figure.tsx";
import { StatusDot } from "./status-dot.tsx";

export type LedgerRowProps = { row: LedgerRowView };

/**
 * One settled ticket in the done ledger: outcome, the facts it settled with, where it lived and what it cost.
 * @primitive LedgerRow
 */
export function LedgerRow(props: LedgerRowProps & { age?: string }) {
  return (
    <a
      class="grid min-h-bar grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 border-b border-border-soft px-3 py-2 text-inherit no-underline hover:bg-surface-2 md:grid-cols-[auto_minmax(0,1fr)_11rem_4rem_3.5rem]"
      href={props.row.path}
      data-component="ledger-row"
      data-ref={props.row.ref}
    >
      <StatusDot word={props.row.glyph} title={props.row.outcome}>
        <span class="sr-only">{props.row.outcome}</span>
      </StatusDot>
      <span class="grid min-w-0 gap-0.5">
        <span class="flex min-w-0 items-baseline gap-2">
          <b class="truncate text-sm font-medium">{props.row.title || "untitled"}</b>
          <span class="shrink-0 font-mono text-xs text-meta">{props.row.ref}</span>
        </span>
        <span class="truncate text-xs text-muted">
          {props.row.outcome} · {props.row.facts}
        </span>
      </span>
      <span class="hidden min-w-0 text-xs text-fg-2 md:grid">
        <span class="truncate">{props.row.feature_title}</span>
        <span class="truncate text-meta">{props.row.repo}</span>
      </span>
      <SpendFigure spend={props.row.spend} class="hidden justify-self-end font-mono text-xs text-fg-2 md:inline-flex" />
      <time class="justify-self-end font-mono text-xs text-fg-2" datetime={props.row.age.stamp}>
        {props.age}
      </time>
    </a>
  );
}
