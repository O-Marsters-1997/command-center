import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Icon, type IconName } from "./icon.tsx";
import { StatusDot } from "./status-dot.tsx";

/** The class a `<details>` takes so a ToolRow in its summary turns its chevron and rings itself when open. */
export const toolCall = "group/ot";

const verbIcons: Record<string, IconName> = { Read: "file", Edit: "pencil", Write: "pencil", Ran: "terminal", Search: "search" };

/**
 * One tool call in a transcript: its verb, its target and an optional trailing meta.
 * @primitive ToolRow
 */
export function ToolRow(props: { verb: string; target: JSX.Element; meta?: JSX.Element; failed?: boolean; expandable?: boolean }) {
  return (
    <span
      data-component="tool-row"
      class="flex min-h-9 w-full min-w-0 items-center gap-2.5 rounded-[10px] px-2.5 text-title font-normal text-muted transition-[background-color,box-shadow] duration-(--motion-fast) ease-(--ease-out) group-open/ot:bg-raised group-open/ot:shadow-[inset_0_0_0_1.5px_var(--color-border-strong)] [--glyph-size:12px]"
      data-failed={props.failed ? "" : undefined}
    >
      <Icon name={verbIcons[props.verb] ?? "wrench"} class="text-icon" />
      <span class="flex-none whitespace-nowrap">{props.verb}</span>
      <span class="min-w-0 flex-1 truncate text-fg in-data-failed:text-s-failed-ink">{props.target}</span>
      <Show when={props.meta}>
        <span class="flex-none text-sm text-meta tabular-nums">{props.meta}</span>
      </Show>
      <Show when={props.failed}>
        <StatusDot word="failed" title="Failed" />
      </Show>
      <Show when={props.expandable}>
        <Icon name="chev" class="size-3.5 text-icon transition-[rotate] duration-(--motion-base) ease-(--ease-out) group-open/ot:rotate-90" />
      </Show>
    </span>
  );
}
