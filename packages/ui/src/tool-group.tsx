import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Icon } from "./icon.tsx";
import { StatusDot } from "./status-dot.tsx";

export const toolRule = "ml-[11px] border-l border-border pl-3.5";

/**
 * A fold of tool calls: closed it shows its summary, open it shows every call.
 * @primitive ToolGroup
 */
export function ToolGroup(props: { summary: string; failed?: string; children: JSX.Element }) {
  return (
    <details data-component="tool-group" class="group/tg flex flex-col">
      <summary class="-ml-1 flex h-[34px] max-w-full cursor-pointer list-none items-center self-start rounded-sm gap-2.5 pr-2 pl-1 text-[15px] text-muted transition-colors duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg [&::-webkit-details-marker]:hidden [&_.glyph::before]:size-[13px]">
        <Icon name="wrench" class="text-icon" />
        <span class="truncate">{props.summary}</span>
        <Show when={props.failed} fallback={<Icon name="check" class="size-3.5 text-icon" />}>
          {(failed) => <StatusDot word="failed" title={failed()} />}
        </Show>
      </summary>
      <div class={`${toolRule} my-1 flex flex-col gap-0.5`}>{props.children}</div>
    </details>
  );
}
