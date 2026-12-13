import type { JSX } from "@solidjs/web";
import { onSettled } from "solid-js";
import { Icon } from "@cc/ui/icon.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";

export const detailsPanelId = "details-panel";

const docked = "(min-width: 900px)";

function PanelHead(props: { title: string }) {
  return (
    <div class="flex min-h-12 items-center gap-0.5 pt-2 pr-2 pb-1 pl-4">
      <b class="min-w-0 flex-1 truncate text-[15px] font-[500]">{props.title}</b>
    </div>
  );
}

export function DetailsPanel(props: { overview: JSX.Element; diff: JSX.Element; checks: JSX.Element; diffCount?: number }) {
  let aside!: HTMLElement;
  onSettled(() => {
    if (typeof window.matchMedia === "function" && window.matchMedia(docked).matches && !aside.matches(":popover-open")) aside.showPopover();
  });
  return (
    <aside
      ref={aside}
      id={detailsPanelId}
      popover="manual"
      aria-label="Session details"
      class="m-0 hidden w-(--panel-w) flex-col overflow-y-auto border-0 bg-panel p-0 text-inherit backdrop:bg-transparent open:fixed open:inset-y-0 open:right-0 open:left-auto open:flex open:h-dvh open:border-l open:border-solid open:border-border max-phone:shadow-overlay max-phone:backdrop:bg-scrim-soft max-phone:open:inset-x-0 max-phone:open:top-auto max-phone:open:bottom-0 max-phone:open:h-[84dvh] max-phone:open:w-auto max-phone:open:rounded-t-2xl max-phone:open:border-0"
    >
      <Tabs
        label="Side panel"
        variant="panel"
        end={
          <button
            type="button"
            data-component="icon-button"
            class="ml-auto inline-grid size-[30px] cursor-pointer place-items-center rounded-sm border-0 bg-transparent text-icon hover:bg-hover hover:text-fg"
            popovertarget={detailsPanelId}
            popovertargetaction="hide"
            aria-label="Close the side panel"
            title="Close  \"
          >
            <Icon name="panel" />
          </button>
        }
        tabs={[
          {
            id: "diff",
            label: "Changes",
            icon: "changes",
            count: props.diffCount,
            panel: (
              <>
                <PanelHead title="Changes" />
                <div class="flex flex-col px-4 py-3.5">{props.diff}</div>
              </>
            ),
          },
          {
            id: "checks",
            label: "Checks",
            icon: "checks",
            panel: (
              <>
                <PanelHead title="Checks" />
                <div class="flex flex-col">{props.checks}</div>
              </>
            ),
          },
          {
            id: "overview",
            label: "Details",
            icon: "details",
            panel: (
              <>
                <PanelHead title="Details" />
                <div class="flex flex-col">{props.overview}</div>
              </>
            ),
          },
        ]}
      />
    </aside>
  );
}
