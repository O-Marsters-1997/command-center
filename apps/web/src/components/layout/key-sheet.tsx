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
        class="w-[min(480px,calc(100vw-24px))] max-h-[76vh] p-0 bg-surface text-fg border-0 rounded-lg shadow-overlay backdrop:bg-[color-mix(in_oklab,var(--color-fg)_18%,transparent)] open:flex open:flex-col"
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
            <Loading fallback={<Skeleton label="Loading shortcuts" />}>
              <For each={keymap()}>
                {(group) => (
                  <>
                    <h3 class="mt-1 mb-1.5 text-xs font-medium text-muted">{group.title}</h3>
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
