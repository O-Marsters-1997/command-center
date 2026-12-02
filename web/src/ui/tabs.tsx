import { Tabs as KTabs } from "@kobalte/core/tabs";
import { For } from "solid-js";
import type { JSX } from "@solidjs/web";
import { pillTab, pillTabs } from "./pill-nav.tsx";

export type Tab = { id: string; label: string; panel: JSX.Element };

/**
 * Pill-styled tabs that keep every panel mounted and hide the unselected.
 * @primitive Tabs
 */
export function Tabs(props: { label: string; tabs: Tab[] }) {
  return (
    <KTabs defaultValue={props.tabs[0]?.id ?? ""}>
      <KTabs.List class={pillTabs()} aria-label={props.label}>
        <For each={props.tabs}>
          {(tab) => (
            <KTabs.Trigger class={pillTab()} value={tab.id}>
              {tab.label}
            </KTabs.Trigger>
          )}
        </For>
      </KTabs.List>
      <For each={props.tabs}>
        {(tab) => (
          <KTabs.Content class="not-data-selected:hidden" value={tab.id} forceMount>
            {tab.panel}
          </KTabs.Content>
        )}
      </For>
    </KTabs>
  );
}
