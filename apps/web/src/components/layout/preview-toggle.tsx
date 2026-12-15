import { For } from "solid-js";
import { choosePreview, previewSource, previewSources } from "../../api/client.ts";

const labels = { live: "Live", capture: "Capture", prototype: "Prototype" } as const;

export function PreviewToggle() {
  const current = previewSource();
  return (
    <div
      data-component="preview-toggle"
      role="group"
      aria-label="Data source"
      class="fixed right-3 bottom-3 z-50 flex gap-0.5 rounded-sm bg-overlay p-0.5 text-sm shadow-overlay"
    >
      <For each={previewSources}>
        {(source) => (
          <button
            type="button"
            aria-pressed={source === current ? "true" : "false"}
            class="h-6 cursor-pointer rounded-xs border-0 bg-transparent px-2 text-muted hover:text-fg aria-pressed:bg-selected aria-pressed:text-fg"
            onClick={() => choosePreview(source)}
          >
            {labels[source]}
          </button>
        )}
      </For>
    </div>
  );
}
