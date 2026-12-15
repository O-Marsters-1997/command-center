import { createMemo, Errored, For, Loading } from "solid-js";
import { get } from "../../api/client.ts";
import { footLink, navCount, railText } from "./styles.ts";
import { Icon } from "@cc/ui/icon.tsx";
import { button } from "@cc/ui/button.tsx";
import { DescriptionList } from "@cc/ui/description-list.tsx";
import { Kbd } from "@cc/ui/kbd.tsx";
import { Skeleton } from "@cc/ui/skeleton.tsx";
import type { KeyGroup } from "@cc/wire/view.ts";

const fetchKeymap = () => get<KeyGroup[]>("/api/keymap");

export function KeySheet() {
  let dialog: HTMLDialogElement | undefined;
  const keymap = createMemo(fetchKeymap);

  return (
    <>
      <button
        type="button"
        class={`${footLink} max-phone:hidden`}
        data-key="?"
        onClick={() => dialog?.showModal()}
      >
        <Icon name="keys" />
        <span class={`flex-1 ${railText}`}>Shortcuts</span>
        <span class={navCount(false)}>
          <Kbd small>?</Kbd>
        </span>
      </button>
      <dialog
        ref={dialog}
        id="key-sheet"
        data-component="key-sheet"
        class="m-auto w-[min(760px,calc(100vw-24px))] max-h-[76vh] p-0 bg-surface text-fg border-0 rounded-lg shadow-overlay backdrop:bg-[color-mix(in_oklab,var(--color-fg)_18%,transparent)] open:flex open:flex-col"
        aria-labelledby="key-sheet-title"
        onClick={(e) => {
          if (e.target === dialog) dialog.close();
        }}
      >
        <form method="dialog" class="flex items-center gap-2 pt-4 pr-4 pl-5">
          <h2 id="key-sheet-title" class="m-0 mr-auto text-title">
            Keyboard shortcuts
          </h2>
          <button type="submit" class={button({ variant: "ghost", small: true })}>
            Close
          </button>
        </form>
        <div class="grid grid-cols-3 gap-5 overflow-y-auto px-5 pt-2 pb-5 max-phone:grid-cols-1">
          <Errored fallback={<p role="alert">Shortcuts failed to load.</p>}>
            <Loading fallback={<Skeleton label="Loading shortcuts" />}>
              <For each={keymap()}>
                {(group) => (
                  <section class="min-w-0">
                    <h3 class="mb-2 text-xs font-medium text-fg-2">{group.title}</h3>
                    <DescriptionList layout="rows">
                      <For each={group.rows}>
                        {(row) => (
                          <div>
                            <dt>
                              <Kbd>{row.keys}</Kbd>
                            </dt>
                            <dd>{row.does}</dd>
                          </div>
                        )}
                      </For>
                    </DescriptionList>
                  </section>
                )}
              </For>
            </Loading>
          </Errored>
        </div>
      </dialog>
    </>
  );
}
