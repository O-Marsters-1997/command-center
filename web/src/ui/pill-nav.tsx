import { For, Show } from "solid-js";

export type PillLink = { href: string; label: string; count?: number; current?: boolean };

export function PillNav(props: { label: string; links: PillLink[] }) {
  return (
    <nav class="pill-tabs" aria-label={props.label}>
      <For each={props.links}>
        {(link) => (
          <a class="pill-tab" href={link.href} aria-current={link.current ? "page" : undefined}>
            {link.label}
            <Show when={link.count !== undefined}>
              {" "}
              <span class="section-count">{link.count}</span>
            </Show>
          </a>
        )}
      </For>
    </nav>
  );
}
