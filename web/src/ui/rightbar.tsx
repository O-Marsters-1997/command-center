import type { JSX } from "@solidjs/web";
import { button } from "./button.tsx";
import { Tabs } from "./tabs.tsx";

export function Rightbar(props: {
  details: JSX.Element;
  activity: JSX.Element;
  inProgress: number;
}) {
  return (
    <>
      <button type="button" class={button({ class: "stack-toggle" })} popovertarget="rightbar">
        Panel
      </button>
      <aside id="rightbar" class="rightbar stack-panel" popover aria-label="Details and activity">
        <input type="checkbox" id="rb-collapse" class="sr-only" aria-label="Sidebar collapsed" />
        <div class="rb-bar">
          <label for="rb-collapse" class="rb-collapse ml-auto" title="Collapse or expand the sidebar">
            <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
              <path d="m9 6 6 6-6 6" />
            </svg>
          </label>
        </div>
        <div class="rb-body">
          <Tabs
            label="Sidebar view"
            tabs={[
              { id: "details", label: "Details", panel: <div class="flex flex-col gap-4 pt-3">{props.details}</div> },
              {
                id: "activity",
                label: props.inProgress > 0 ? `Activity · ${props.inProgress}` : "Activity",
                panel: <div class="flex flex-col gap-4 pt-3">{props.activity}</div>,
              },
            ]}
          />
        </div>
      </aside>
    </>
  );
}
