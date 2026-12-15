import type { JSX } from "@solidjs/web";
import { button } from "@cc/ui/button.tsx";
import { Icon } from "@cc/ui/icon.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";

/** The right sidebar with Details and Activity tabs; a popover panel below 1180px. */
export function Rightbar(props: {
  details: JSX.Element;
  activity: JSX.Element;
  /** Count of tickets in progress, shown on the Activity tab. */
  inProgress: number;
}) {
  return (
    <>
      <button
        type="button"
        class={button({
          class: "hidden max-[1179px]:row-start-1 max-[1179px]:inline-flex max-[1179px]:justify-self-end",
        })}
        popovertarget="rightbar"
      >
        Panel
      </button>
      <aside
        id="rightbar"
        data-component="rightbar"
        class="group/rb sticky top-0 m-0 flex h-auto w-auto flex-col gap-4 overflow-visible border-0 border-l border-border-soft bg-surface px-3 py-4 text-inherit max-[1179px]:not-popover-open:hidden max-[1179px]:popover-open:fixed max-[1179px]:popover-open:top-[calc(var(--spacing-bar)+var(--spacing-2))] max-[1179px]:popover-open:right-2 max-[1179px]:popover-open:bottom-2 max-[1179px]:popover-open:left-auto max-[1179px]:popover-open:w-[300px] max-[1179px]:popover-open:max-w-[calc(100vw-var(--spacing-4))] max-[1179px]:popover-open:overflow-y-auto max-[1179px]:popover-open:rounded-lg max-[1179px]:popover-open:shadow-overlay"
        popover
        aria-label="Details and activity"
      >
        <input type="checkbox" id="rb-collapse" class="sr-only" aria-label="Sidebar collapsed" />
        <div class="flex items-center justify-between gap-2">
          <label
            for="rb-collapse"
            class="ml-auto inline-flex min-h-7 cursor-pointer items-center gap-1 rounded-full px-3 text-sm font-medium text-fg-2 group-has-[#rb-collapse:focus-visible]/rb:shadow-focus max-[1179px]:hidden"
            title="Collapse or expand the sidebar"
          >
            <Icon
              name="chev"
              class="transition-transform duration-150 min-[1180px]:group-has-[#rb-collapse:checked]/rb:rotate-180"
            />
          </label>
        </div>
        <div class="min-[1180px]:group-has-[#rb-collapse:checked]/rb:hidden">
          <Tabs
            label="Sidebar view"
            tabs={[
              { id: "details", label: "Details", panel: <div class="flex flex-col gap-4 pt-3">{props.details}</div> },
              {
                id: "activity",
                get label() {
                  return props.inProgress > 0 ? `Activity · ${props.inProgress}` : "Activity";
                },
                panel: <div class="flex flex-col gap-4 pt-3">{props.activity}</div>,
              },
            ]}
          />
        </div>
      </aside>
    </>
  );
}
