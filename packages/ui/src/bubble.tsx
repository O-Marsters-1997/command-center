import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { StatusDot } from "./status-dot.tsx";

/**
 * The owner's message in a transcript, right-aligned; `queued` outlines one not yet sent.
 * @primitive Bubble
 */
export function Bubble(props: { meta: JSX.Element; queued?: boolean; children: JSX.Element }) {
  return (
    <div data-component="bubble" class="my-1 flex flex-col items-end gap-1" data-queued={props.queued ? "" : undefined}>
      <div
        data-part="body"
        class={[
          "max-w-[min(82%,560px)] rounded-bubble px-[18px] py-3",
          props.queued ? "text-fg-2 shadow-[inset_0_0_0_1px_var(--color-border)]" : "bg-bubble-bg text-fg",
        ]}
      >
        <p class="m-0 line-clamp-6 text-read leading-read whitespace-pre-wrap [overflow-wrap:anywhere]">
          {props.children}
        </p>
      </div>
      <span class="flex items-center gap-2 text-sm text-meta [&_.glyph::before]:size-3">
        <Show when={props.queued}>
          <StatusDot word="pending" title="Queued" />
        </Show>
        {props.meta}
      </span>
    </div>
  );
}
