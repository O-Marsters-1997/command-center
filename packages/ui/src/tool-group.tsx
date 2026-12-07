import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Icon } from "./icon.tsx";

export const toolRule = "ml-1.5 border-l border-border-soft pl-[9px]";

/**
 * A fold of tool calls: closed it shows its summary and its last rows, open it shows every row.
 * @primitive ToolGroup
 */
export function ToolGroup(props: { summary: string; failed?: string; tail: JSX.Element; children: JSX.Element }) {
  return (
    <details data-component="tool-group" class="group/tg -my-0.5 flex flex-col">
      <summary class="flex cursor-pointer list-none flex-col [&::-webkit-details-marker]:hidden">
        <span class="-ml-0.5 inline-flex h-6 max-w-full items-center gap-1.5 self-start rounded-sm pr-1.5 pl-0.5 text-muted transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg">
          <Icon name="chev" class="size-3.5 transition-[rotate] duration-(--motion-base) ease-(--ease-out) group-open/tg:rotate-90" />
          <span class="truncate">{props.summary}</span>
          <Show when={props.failed}>
            <span class="text-s-failed-ink tabular-nums">· {props.failed}</span>
          </Show>
        </span>
        <span class={`${toolRule} flex flex-col opacity-85 group-open/tg:hidden`}>{props.tail}</span>
      </summary>
      <div class={`${toolRule} flex flex-col py-0.5`}>{props.children}</div>
    </details>
  );
}
