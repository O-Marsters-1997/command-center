import type { JSX } from "@solidjs/web";
import { Icon } from "@cc/ui/icon.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";

export const detailsPanelId = "details-panel";

export function DetailsPanel(props: { overview: JSX.Element; diff: JSX.Element }) {
  return (
    <aside
      id={detailsPanelId}
      popover="manual"
      aria-label="Session details"
      class="m-0 hidden w-(--panel-w) flex-col overflow-y-auto border-0 bg-panel p-0 text-inherit shadow-overlay popover-open:fixed popover-open:top-2 popover-open:right-2 popover-open:bottom-2 popover-open:left-auto popover-open:flex popover-open:rounded-lg max-phone:popover-open:inset-x-0 max-phone:popover-open:top-auto max-phone:popover-open:bottom-0 max-phone:popover-open:h-[84dvh] max-phone:popover-open:w-auto max-phone:popover-open:rounded-t-2xl max-phone:popover-open:rounded-b-none"
    >
      <div class="relative flex flex-col gap-4 p-4">
        <button
          type="button"
          class="absolute top-3 right-2 inline-grid size-[30px] cursor-pointer place-items-center rounded-sm border-0 bg-transparent text-muted hover:bg-hover hover:text-fg"
          popovertarget={detailsPanelId}
          popovertargetaction="hide"
          aria-label="Close the details"
        >
          <Icon name="x" />
        </button>
        <Tabs
          label="Details view"
          tabs={[
            { id: "overview", label: "Overview", panel: <div class="flex flex-col gap-4 pt-3">{props.overview}</div> },
            { id: "diff", label: "Diff", panel: <div class="flex flex-col gap-2 pt-3">{props.diff}</div> },
          ]}
        />
      </div>
    </aside>
  );
}
