import { createMemo, Errored, For, Loading } from "solid-js";
import { sidebarItem } from "./rail-styles.ts";
import { button } from "@cc/ui/button.tsx";
import type { KeyGroup } from "@cc/wire/view.ts";

async function fetchKeymap(): Promise<KeyGroup[]> {
  const res = await fetch("/api/keymap");
  if (!res.ok) throw new Error(`keymap: ${res.status}`);
  return res.json();
}

export function KeySheet() {
  let dialog: HTMLDialogElement | undefined;
  const keymap = createMemo(fetchKeymap);

  return (
    <>
      <button
        type="button"
        class={sidebarItem}
        data-key="?"
        onClick={() => dialog?.showModal()}
      >
        <span class="min-[760px]:group-data-[collapsed]/app:sr-only">Shortcuts</span>
        <kbd class="ml-auto text-meta min-[760px]:group-data-[collapsed]/app:hidden">?</kbd>
      </button>
      <dialog
        ref={dialog}
        id="key-sheet"
        class="w-[min(480px,calc(100vw-24px))] max-h-[76vh] p-0 bg-surface text-fg border-0 rounded-xl shadow-overlay backdrop:bg-[color-mix(in_oklab,var(--color-fg)_18%,transparent)] open:flex open:flex-col"
        aria-labelledby="key-sheet-title"
      >
        <form
          method="dialog"
          class="flex items-center gap-2 pt-3.5 pr-3 pb-3 pl-[18px] border-b border-border-soft"
        >
          <h2 id="key-sheet-title" class="m-0 mr-auto text-md font-semibold tracking-display">
            Keyboard shortcuts
          </h2>
          <button type="submit" class={button({ variant: "ghost", small: true })}>
            Close
          </button>
        </form>
        <div class="overflow-y-auto px-[18px] py-3.5">
          <Errored fallback={<p role="alert">Shortcuts failed to load.</p>}>
            <Loading fallback={<p>Loading shortcuts…</p>}>
              <For each={keymap()}>
                {(group) => (
                  <>
                    <h3 class="mt-1 mb-1.5 text-xs font-medium text-muted">{group.title}</h3>
                    <dl class="flex flex-col gap-2 mt-0 mx-0 mb-2.5 text-sm">
                      <For each={group.rows}>
                        {(row) => (
                          <div class="grid grid-cols-[11rem_1fr] gap-[18px] items-center">
                            <dt class="flex gap-1 items-center">
                              <kbd>{row.keys}</kbd>
                            </dt>
                            <dd class="m-0 text-fg-2">{row.does}</dd>
                          </div>
                        )}
                      </For>
                    </dl>
                  </>
                )}
              </For>
            </Loading>
          </Errored>
        </div>
      </dialog>
    </>
  );
}
