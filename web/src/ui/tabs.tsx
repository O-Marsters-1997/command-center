import { createSignal, createUniqueId, flush, For } from "solid-js";
import type { JSX } from "@solidjs/web";

export type Tab = { id: string; label: string; panel: JSX.Element };

export function Tabs(props: { label: string; tabs: Tab[] }) {
  const base = createUniqueId();
  const [selected, setSelected] = createSignal<string>();
  const current = () => {
    const id = selected();
    return props.tabs.some((t) => t.id === id) ? id : props.tabs[0]?.id;
  };
  let list!: HTMLDivElement;

  const move = (e: KeyboardEvent) => {
    if (e.altKey || e.ctrlKey || e.metaKey) return;
    const tabs = props.tabs;
    const at = tabs.findIndex((t) => t.id === current());
    const to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: tabs.length - 1 }[e.key];
    if (to === undefined) return;
    e.preventDefault();
    const next = tabs[(to + tabs.length) % tabs.length];
    if (!next) return;
    setSelected(next.id);
    flush();
    list.querySelector<HTMLElement>(`[data-tab="${next.id}"]`)?.focus();
  };

  return (
    <div>
      <div class="pill-tabs" role="tablist" aria-label={props.label} ref={list} onKeyDown={move}>
        <For each={props.tabs}>
          {(tab) => (
            <button
              type="button"
              class="pill-tab"
              role="tab"
              id={`${base}-${tab.id}`}
              data-tab={tab.id}
              aria-controls={`${base}-${tab.id}-panel`}
              aria-selected={current() === tab.id ? "true" : "false"}
              tabindex={current() === tab.id ? 0 : -1}
              onClick={() => setSelected(tab.id)}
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
            id={`${base}-${tab.id}-panel`}
            aria-labelledby={`${base}-${tab.id}`}
            hidden={current() !== tab.id}
          >
            {tab.panel}
          </div>
        )}
      </For>
    </div>
  );
}
