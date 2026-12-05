import type { JSX } from "@solidjs/web";
import { button } from "@cc/ui/button.tsx";
import { Tabs } from "@cc/ui/tabs.tsx";

export function DetailsPanel(props: { overview: JSX.Element; diff: JSX.Element }) {
  return (
    <>
      <button type="button" class={button({ class: "justify-self-end" })} popovertarget="details-panel">
        Details
      </button>
      <aside
        id="details-panel"
        popover="manual"
        aria-label="Session details"
        class="m-0 hidden w-[340px] flex-col gap-4 overflow-y-auto border border-border-soft bg-surface p-4 text-inherit shadow-overlay popover-open:fixed popover-open:top-[calc(var(--bar-h)+var(--space-2))] popover-open:right-2 popover-open:bottom-2 popover-open:left-auto popover-open:flex popover-open:rounded-lg max-phone:popover-open:inset-x-0 max-phone:popover-open:top-auto max-phone:popover-open:bottom-0 max-phone:popover-open:h-[70dvh] max-phone:popover-open:w-auto max-phone:popover-open:rounded-b-none"
      >
        <div class="flex items-center justify-between gap-2">
          <h2 class="m-0 text-md font-semibold tracking-tight">Details</h2>
          <button
            type="button"
            class={button({ variant: "ghost", small: true, class: "max-phone:min-h-(--hit-min)" })}
            popovertarget="details-panel"
            popovertargetaction="hide"
          >
            Close
          </button>
        </div>
        <Tabs
          label="Details view"
          tabs={[
            { id: "overview", label: "Overview", panel: <div class="flex flex-col gap-4 pt-3">{props.overview}</div> },
            { id: "diff", label: "Diff", panel: <div class="flex flex-col gap-2 pt-3">{props.diff}</div> },
          ]}
        />
      </aside>
    </>
  );
}
