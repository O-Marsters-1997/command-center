import { createSignal, createUniqueId, For } from "solid-js";
import type { JSX } from "@solidjs/web";
import { pillTab, pillTabs } from "./pill-nav.tsx";

export type Tab = { id: string; label: string; panel: JSX.Element };

/**
 * Pill-styled tabs that keep every panel mounted and hide the unselected.
 * @primitive Tabs
 */
export function Tabs(props: { label: string; tabs: Tab[] }) {
  const [chosen, setCurrent] = createSignal<string | undefined>(undefined, { name: "tabs-chosen" });
  const current = () => (props.tabs.some((t) => t.id === chosen()) ? chosen() : props.tabs[0]?.id);
  const base = createUniqueId();
  let list!: HTMLDivElement;

  const onKeyDown = (e: KeyboardEvent) => {
    const step = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
    const last = props.tabs.length - 1;
    const at = props.tabs.findIndex((t) => t.id === current());
    const to = e.key === "Home" ? 0 : e.key === "End" ? last : (at + step + last + 1) % (last + 1);
    const next = props.tabs[to];
    if (!next || (step === 0 && e.key !== "Home" && e.key !== "End")) return;
    e.preventDefault();
    setCurrent(next.id);
    list.querySelector<HTMLElement>(`[data-tab="${next.id}"]`)?.focus();
  };

  return (
    <div>
      <div ref={list} role="tablist" class={pillTabs()} aria-label={props.label} onKeyDown={onKeyDown}>
        <For each={props.tabs}>
          {(tab) => (
            <button
              type="button"
              role="tab"
              id={`${base}-tab-${tab.id}`}
              data-tab={tab.id}
              class={pillTab()}
              aria-selected={current() === tab.id ? "true" : "false"}
              aria-controls={`${base}-panel-${tab.id}`}
              tabindex={current() === tab.id ? 0 : -1}
              onClick={() => setCurrent(tab.id)}
            >
              {tab.label}
            </button>
          )}
        </For>
      </div>
      <For each={props.tabs}>
        {(tab) => (
          <div
            role="tabpanel"
            id={`${base}-panel-${tab.id}`}
            aria-labelledby={`${base}-tab-${tab.id}`}
            hidden={current() !== tab.id}
          >
            {tab.panel}
          </div>
        )}
      </For>
    </div>
  );
}
