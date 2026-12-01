import { createMemo, Errored, For, Loading } from "solid-js";
import { sidebarItem } from "./rail-styles.ts";
import { button } from "./ui/button.tsx";
import type { KeyGroup } from "./wire/view.ts";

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
      <dialog ref={dialog} id="key-sheet" class="key-sheet" aria-labelledby="key-sheet-title">
        <form method="dialog" class="key-sheet-head">
          <h2 id="key-sheet-title">Keyboard shortcuts</h2>
          <button type="submit" class={button({ variant: "ghost", small: true })}>
            Close
          </button>
        </form>
        <div class="key-sheet-body">
          <Errored fallback={<p role="alert">Shortcuts failed to load.</p>}>
            <Loading fallback={<p>Loading shortcuts…</p>}>
              <For each={keymap()}>
                {(group) => (
                  <>
                    <h3 class="key-group">{group.title}</h3>
                    <dl class="key-list">
                      <For each={group.rows}>
                        {(row) => (
                          <div class="key-row">
                            <dt>
                              <kbd>{row.keys}</kbd>
                            </dt>
                            <dd>{row.does}</dd>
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
