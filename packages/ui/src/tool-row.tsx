import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { StatusDot } from "./status-dot.tsx";

/**
 * One tool call in a transcript: its verb, its mono target and an optional trailing meta.
 * @primitive ToolRow
 */
export function ToolRow(props: { verb: string; target: JSX.Element; meta?: JSX.Element; failed?: boolean }) {
  return (
    <span
      data-component="tool-row"
      class="flex h-[22px] min-w-0 items-center gap-2 text-[12.5px] text-muted data-failed:text-s-failed-ink [&_.glyph::before]:size-3"
      data-failed={props.failed ? "" : undefined}
    >
      <Show when={props.failed}>
        <StatusDot word="failed" title="Failed" />
      </Show>
      <span class="min-w-[3.6em] flex-none whitespace-nowrap">{props.verb}</span>
      <span class="min-w-0 flex-1 truncate font-mono text-xs tracking-normal [font-variant-ligatures:none] max-phone:text-[11px]">
        {props.target}
      </span>
      <Show when={props.meta}>
        <span class="flex-none font-mono text-[11px] tracking-normal text-meta tabular-nums">{props.meta}</span>
      </Show>
    </span>
  );
}
