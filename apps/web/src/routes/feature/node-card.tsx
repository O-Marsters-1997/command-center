import { StatusDot } from "@cc/ui/status-dot.tsx";
import type { Row } from "@cc/wire/view.ts";
import { subline } from "./graph-card.ts";

const tone: Partial<Record<Row["glyph"], string>> = {
  attention: "border-accent-line bg-s-attention-soft [--glyph-weight:var(--font-weight-semibold)] [--glyph-fg:var(--color-accent-ink)]",
  failed: "border-s-failed-line bg-s-failed-soft [--glyph-weight:var(--font-weight-semibold)] [--glyph-fg:var(--color-s-failed-ink)]",
};

export const nodeCard = (glyph: Row["glyph"]) =>
  [
    "flex cursor-pointer flex-col justify-center gap-[3px] rounded-lg border px-3 py-2 text-left no-underline text-inherit [font:inherit]",
    glyph === "blocked"
      ? "border-dashed border-border-strong bg-canvas"
      : (tone[glyph] ?? "border-border bg-raised hover:border-border-strong"),
  ].join(" ");

export function NodeBody(props: { node: Row }) {
  return (
    <>
      <span data-component="node-body" data-part="gn-top" class="flex min-w-0 items-center gap-2 pr-[var(--node-top-pr,0)] text-sm">
        <StatusDot word={props.node.glyph} pulse={props.node.alive}>
          {props.node.label}
        </StatusDot>
        <span class="ml-auto min-w-0 truncate text-meta tabular-nums">{props.node.ref}</span>
      </span>
      <span class="min-w-0 truncate font-medium text-fg">{props.node.title || "untitled"}</span>
      <span class="min-w-0 truncate text-sm text-meta">{subline(props.node)}</span>
    </>
  );
}
