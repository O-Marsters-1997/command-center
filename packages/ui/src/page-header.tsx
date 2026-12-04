import type { JSX } from "@solidjs/web";
import { children, Show } from "solid-js";

/**
 * The lead of a page: an optional mobile link back to the sections list, then a one-line purpose.
 * @primitive PageHeader
 */
export function PageHeader(props: { back?: string; class?: string; children?: JSX.Element }) {
  const purpose = children(() => props.children);
  return (
    <>
      <Show when={props.back}>
        {(href) => (
          <a
            class="mb-3 hidden min-h-(--hit-min) items-center text-fg-2 max-[759px]:inline-flex"
            href={href()}
          >
            ‹ Sections
          </a>
        )}
      </Show>
      <Show when={purpose()}>
        <p class={["mb-5 text-sm text-muted", props.class]}>{purpose()}</p>
      </Show>
    </>
  );
}
