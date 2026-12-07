import type { JSX } from "@solidjs/web";
import { Show } from "solid-js";

/**
 * The heading above a section: title, optional count, and an aside pushed to the right.
 * @primitive SectionHead
 */
export function SectionHead(props: { title: JSX.Element; count?: JSX.Element; aside?: JSX.Element; class?: string }) {
  return (
    <div data-component="section-head" class={["mb-2 flex min-h-7 items-center gap-2.5", props.class]}>
      <h2 class="m-0 flex items-center gap-2 text-ui font-semibold text-fg">
        {props.title}
        <Show when={props.count !== undefined}>
          <span class="font-normal text-meta tabular-nums">{props.count}</span>
        </Show>
      </h2>
      <Show when={props.aside}>
        <div class="ml-auto flex items-center gap-2 text-sm text-meta">{props.aside}</div>
      </Show>
    </div>
  );
}
