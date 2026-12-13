import type { JSX } from "@solidjs/web";
import { Icon } from "@cc/ui/icon.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";

export const detailsPanelId = "details-panel";

export function DetailsPanel(props: { overview: JSX.Element; diff: JSX.Element; diffCount?: number }) {
  return (
    <aside
      id={detailsPanelId}
      popover="manual"
      aria-label="Session details"
      class="m-0 hidden w-(--panel-w) backdrop:bg-scrim-soft flex-col overflow-y-auto border-0 bg-panel p-0 text-inherit shadow-overlay open:fixed open:top-2 open:right-2 open:bottom-2 open:left-auto open:h-auto open:flex open:rounded-lg max-phone:open:inset-x-0 max-phone:open:top-auto max-phone:open:bottom-0 max-phone:open:h-[84dvh] max-phone:open:w-auto max-phone:open:rounded-t-2xl max-phone:open:rounded-b-none"
    >
      <Tabs
        label="Details view"
        variant="panel"
        end={
          <button
            type="button"
            data-component="icon-button"
            class="ml-auto inline-grid size-[30px] cursor-pointer place-items-center rounded-sm border-0 bg-transparent text-muted hover:bg-hover hover:text-fg"
            popovertarget={detailsPanelId}
            popovertargetaction="hide"
            aria-label="Close the details"
          >
            <Icon name="x" />
          </button>
        }
        tabs={[
          { id: "overview", label: "Overview", panel: <div class="flex flex-col">{props.overview}</div> },
          { id: "diff", label: "Diff", count: props.diffCount, panel: <div class="flex flex-col px-4 py-3.5">{props.diff}</div> },
        ]}
      />
    </aside>
  );
}
