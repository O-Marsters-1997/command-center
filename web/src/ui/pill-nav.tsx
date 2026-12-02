import { For, Show } from "solid-js";
import { tv } from "tailwind-variants";
import { sectionCount } from "../page-styles.ts";

const pill = tv({
  slots: {
    tabs: "inline-flex self-end gap-0.5 mb-4 p-0.5 border border-border rounded-full bg-surface-2 max-[759px]:max-w-full max-[759px]:overflow-x-auto",
    tab: "inline-flex items-center gap-1 min-h-7 px-3 border-0 rounded-full bg-transparent text-fg-2 font-medium font-[inherit] no-underline cursor-pointer focus-visible:shadow-focus aria-[current=page]:bg-surface aria-[current=page]:text-fg aria-[current=page]:shadow-[0_0_0_1px_var(--color-border),0_1px_0_var(--color-shadow-hairline)] aria-selected:bg-surface aria-selected:text-fg aria-selected:shadow-[0_0_0_1px_var(--color-border),0_1px_0_var(--color-shadow-hairline)] max-[759px]:h-auto max-[759px]:min-h-(--hit-min) max-[759px]:whitespace-nowrap",
  },
});

export const { tabs: pillTabs, tab: pillTab } = pill();

export type PillLink = { href: string; label: string; count?: number; current?: boolean };

/** A row of pill links for switching between sibling pages, marking the current one. */
export function PillNav(props: { label: string; links: PillLink[] }) {
  return (
    <nav class={pillTabs()} aria-label={props.label}>
      <For each={props.links}>
        {(link) => (
          <a class={pillTab()} href={link.href} aria-current={link.current ? "page" : undefined}>
            {link.label}
            <Show when={link.count !== undefined}>
              {" "}
              <span class={sectionCount}>{link.count}</span>
            </Show>
          </a>
        )}
      </For>
    </nav>
  );
}
