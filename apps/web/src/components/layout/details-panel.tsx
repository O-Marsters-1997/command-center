import type { JSX } from "@solidjs/web";
import { Icon } from "@cc/ui/icon.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";

export const detailsPanelId = "details-panel";

export function DetailsPanel(props: { overview: JSX.Element; files: JSX.Element; diff: JSX.Element }) {
  return (
    <aside
      id={detailsPanelId}
      popover="manual"
      aria-label="Session details"
      class="m-0 hidden w-(--panel-w) flex-col overflow-y-auto border-0 bg-panel p-0 text-inherit shadow-overlay open:fixed open:top-2 open:right-2 open:bottom-2 open:left-auto open:h-auto open:flex open:rounded-lg max-phone:open:inset-x-0 max-phone:open:top-auto max-phone:open:bottom-0 max-phone:open:h-[84dvh] max-phone:open:w-auto max-phone:open:rounded-t-2xl max-phone:open:rounded-b-none"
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
            { id: "overview", label: "Overview", panel: <div class="-mx-4 flex flex-col">{props.overview}</div> },
            { id: "files", label: "Files", panel: <div class="flex flex-col gap-2 pt-3">{props.files}</div> },
            { id: "diff", label: "Diff", panel: <div class="flex flex-col gap-2 pt-3">{props.diff}</div> },
          ]}
        />
      </div>
    </aside>
  );
}
