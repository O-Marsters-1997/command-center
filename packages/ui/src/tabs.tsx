import { createSignal, createUniqueId, For, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";
import { Icon, type IconName } from "./icon.tsx";

const pill = tv({
  slots: {
    bar: "contents",
    tabs: "inline-flex self-end gap-0.5 mb-4 p-0.5 rounded-sm bg-hover max-phone:max-w-full max-phone:overflow-x-auto",
    tab: "inline-flex items-center gap-1 h-[26px] px-2.5 border-0 rounded-xs bg-transparent text-muted font-medium whitespace-nowrap transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:text-fg font-[inherit] no-underline cursor-pointer focus-visible:shadow-focus aria-[current=page]:bg-raised aria-[current=page]:text-fg aria-[current=page]:shadow-[0_0_0_1px_var(--color-border),0_1px_2px_oklch(0.2_0.01_90/0.05)] aria-selected:bg-raised aria-selected:text-fg aria-selected:shadow-[0_0_0_1px_var(--color-border),0_1px_2px_oklch(0.2_0.01_90/0.05)] max-phone:h-auto max-phone:min-h-(--hit-min)",
  },
});

export const { tabs: pillTabs, tab: pillTab } = pill();

const underline = tv({
  slots: {
    tabs: "flex w-fit items-center gap-1 max-phone:w-max",
    tab: "relative inline-flex h-9 items-center gap-1.5 border-0 bg-transparent px-2 text-muted font-medium font-[inherit] no-underline whitespace-nowrap cursor-pointer hover:text-fg focus-visible:shadow-focus aria-[current=page]:text-fg aria-selected:text-fg aria-[current=page]:after:absolute aria-[current=page]:after:inset-x-2 aria-[current=page]:after:-bottom-px aria-[current=page]:after:h-[1.5px] aria-[current=page]:after:rounded-[1px] aria-[current=page]:after:bg-fg aria-[current=page]:after:content-[''] aria-selected:after:absolute aria-selected:after:inset-x-2 aria-selected:after:-bottom-px aria-selected:after:h-[1.5px] aria-selected:after:rounded-[1px] aria-selected:after:bg-fg aria-selected:after:content-[''] max-phone:min-h-(--hit-min)",
  },
});

export const { tabs: barTabs, tab: barTab } = underline();

const panelBar = tv({
  slots: {
    bar: "sticky top-0 z-10 flex h-(--bar-h) flex-none items-center bg-panel gap-1 border-0 border-b border-solid border-b-border py-0 px-2.5",
    tabs: "flex items-center gap-1",
    tab: "relative inline-grid h-[30px] w-9 cursor-pointer place-items-center rounded-sm border-0 bg-transparent p-0 text-icon transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg focus-visible:shadow-focus aria-selected:text-fg aria-selected:after:absolute aria-selected:after:inset-x-2 aria-selected:after:-bottom-[11px] aria-selected:after:h-0.5 aria-selected:after:rounded-[2px] aria-selected:after:bg-fg aria-selected:after:content-[''] [&_svg]:size-[18px]",
  },
});

const variants = { pill: pill(), panel: panelBar() };

export type TabLink = { href: string; label: string; count?: number; current?: boolean; icon?: IconName };

/**
 * Underline links for switching between sibling views of a page, marking the current one.
 * @primitive TabLinks
 */
export function TabLinks(props: { label: string; links: TabLink[] }) {
  return (
    <nav data-component="tab-links" class={barTabs()} aria-label={props.label}>
      <For each={props.links}>
        {(link) => (
          <a class={barTab()} href={link.href} aria-current={link.current ? "page" : undefined}>
            <Show when={link.icon}>{(name) => <Icon name={name()} class="size-3.5" />}</Show>
            {link.label}
            <Show when={link.count !== undefined}>
              <span class="font-normal text-meta tabular-nums">{link.count}</span>
            </Show>
          </a>
        )}
      </For>
    </nav>
  );
}

export type Tab = { id: string; label: string; count?: number | undefined; icon?: IconName; panel: JSX.Element };

/**
 * Tabs that keep every panel mounted and hide the unselected. The panel variant is a full-width
 * bar with an optional trailing slot.
 * @primitive Tabs
 */
export function Tabs(props: { label: string; tabs: Tab[]; variant?: "pill" | "panel"; end?: JSX.Element }) {
  const styles = () => variants[props.variant ?? "pill"];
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
    <div data-component="tabs">
      <div data-part="bar" class={styles().bar()}>
        <div ref={list} role="tablist" class={styles().tabs()} aria-label={props.label} onKeyDown={onKeyDown}>
          <For each={props.tabs}>
            {(tab) => (
              <button
                type="button"
                role="tab"
                id={`${base}-tab-${tab.id}`}
                data-tab={tab.id}
                class={styles().tab()}
                aria-selected={current() === tab.id ? "true" : "false"}
                aria-controls={`${base}-panel-${tab.id}`}
                tabindex={current() === tab.id ? 0 : -1}
                title={tab.icon ? tab.label : undefined}
                onClick={() => setCurrent(tab.id)}
              >
                <Show
                  when={tab.icon}
                  fallback={
                    <>
                      {tab.label}
                      <Show when={tab.count !== undefined}>
                        <span class="font-normal text-meta tabular-nums">{tab.count}</span>
                      </Show>
                    </>
                  }
                >
                  {(name) => (
                    <>
                      <Icon name={name()} />
                      <span class="sr-only">{tab.label}</span>
                      <Show when={tab.count !== undefined}>
                        <span class="absolute top-px right-0 min-w-3.5 rounded-[7px] bg-panel px-[3px] text-[10px] leading-[14px] text-meta tabular-nums">
                          {tab.count}
                        </span>
                      </Show>
                    </>
                  )}
                </Show>
              </button>
            )}
          </For>
        </div>
        {props.end}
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
