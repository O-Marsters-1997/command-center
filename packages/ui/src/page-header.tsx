import type { JSX } from "@solidjs/web";
import { Show } from "solid-js";

/**
 * The bar every page opens with: crumb and title, a one-line summary, actions on the right and
 * optional tabs on a hairline beneath.
 * @primitive PageBar
 */
export function PageBar(props: {
  title: JSX.Element;
  crumb?: JSX.Element;
  sub?: JSX.Element;
  actions?: JSX.Element;
  tabs?: JSX.Element;
  mono?: boolean;
  class?: string;
}) {
  return (
    <header
      data-component="page-bar"
      class={[
        "sticky top-0 z-10 -mx-8 min-[900px]:-mx-gutter -mt-8 mb-6 bg-canvas after:pointer-events-none after:absolute after:inset-x-0 after:top-full after:h-4 after:bg-linear-to-b after:from-canvas after:to-transparent after:content-[''] max-phone:-mx-3 max-phone:-mt-4",
        props.class,
      ]}
    >
      <div data-part="bar" class="px-8 min-[900px]:px-gutter max-phone:pr-2 max-phone:pl-1">
       <div class="mx-auto flex min-h-bar max-w-page items-center gap-2 py-2 max-phone:py-1.5">
        <div class="flex min-w-0 flex-1 items-baseline gap-3 max-phone:pl-10">
          <Show when={props.crumb}>
            <span class="inline-flex items-center gap-1.5 font-medium whitespace-nowrap text-muted">{props.crumb}</span>
          </Show>
          <h1
            data-part="title"
            class={[
              "m-0 text-title font-semibold tracking-[-0.012em] whitespace-nowrap max-phone:text-md",
              { "font-mono": props.mono },
            ]}
          >
            {props.title}
          </h1>
          <Show when={props.sub}>
            <p data-part="sub" class="m-0 min-w-0 truncate text-sm text-meta max-phone:hidden">{props.sub}</p>
          </Show>
        </div>
        <Show when={props.actions}>
          <div data-part="actions" class="flex flex-none items-center gap-1.5">{props.actions}</div>
        </Show>
       </div>
      </div>
      <Show when={props.tabs}>
        <div data-part="tabs" class="border-b border-b-border-soft px-8 min-[900px]:px-gutter max-phone:overflow-x-auto max-phone:px-2.5">
          <div class="mx-auto flex max-w-page items-center gap-1">{props.tabs}</div>
        </div>
      </Show>
    </header>
  );
}
