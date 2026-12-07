import type { JSX } from "@solidjs/web";
import { For, Show } from "solid-js";

/**
 * One row of a list: a lead glyph, a title with a reference, a dot-separated meta line, and trailing facts.
 * With `href` the whole row is a link.
 * @primitive ListRow
 */
export function ListRow(props: {
  title: JSX.Element;
  lead?: JSX.Element;
  reference?: JSX.Element;
  meta?: readonly string[];
  tail?: JSX.Element;
  trail?: JSX.Element;
  href?: string;
  class?: string;
}) {
  const body = (
    <>
      <Show when={props.lead}>
        <span class="flex flex-none">{props.lead}</span>
      </Show>
      <div class="flex min-w-0 flex-1 flex-col gap-0.5">
        <div class="flex min-w-0 items-baseline gap-2 font-medium text-fg">
          <span class="min-w-0 truncate">{props.title}</span>
          <Show when={props.reference}>
            <span class="flex-none text-sm font-normal text-meta tabular-nums">{props.reference}</span>
          </Show>
        </div>
        <Show when={props.meta?.length}>
          <div class="flex min-w-0 items-center gap-1.5 overflow-hidden text-sm whitespace-nowrap text-meta">
            <For each={props.meta}>
              {(item, i) => (
                <>
                  <Show when={i() > 0}>
                    <span class="text-border-strong">·</span>
                  </Show>
                  <span class="truncate">{item}</span>
                </>
              )}
            </For>
          </div>
        </Show>
        <Show when={props.tail}>
          <div class="mt-0.5 truncate text-xs text-muted">{props.tail}</div>
        </Show>
      </div>
      <Show when={props.trail}>
        <div class="flex flex-none items-center gap-2 text-sm whitespace-nowrap text-meta tabular-nums">{props.trail}</div>
      </Show>
    </>
  );
  const cls = () => ["flex min-h-11 min-w-0 items-center gap-3 px-3.5 py-2 text-fg-2 no-underline", props.class];
  return (
    <Show when={props.href} fallback={<div data-component="list-row" class={cls()}>{body}</div>}>
      {(href) => (
        <a data-component="list-row" href={href()} class={[cls(), "transition-colors duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:no-underline"]}>
          {body}
        </a>
      )}
    </Show>
  );
}
