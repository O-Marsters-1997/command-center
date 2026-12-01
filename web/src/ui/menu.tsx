import { createUniqueId, For } from "solid-js";

export type MenuItem = { label: string; onSelect: () => void };

export function Menu(props: { label: string; items: MenuItem[] }) {
  const id = createUniqueId();
  const anchor = `--menu-${id}`;
  let popover!: HTMLDivElement;

  return (
    <>
      <button type="button" class="btn" popovertarget={id} style={{ "anchor-name": anchor }}>
        {props.label}
      </button>
      <div id={id} ref={popover} popover class="menu" style={{ "--anchor": anchor }}>
        <For each={props.items}>
          {(item) => (
            <button
              type="button"
              class="btn btn-ghost"
              onClick={() => {
                popover.hidePopover();
                item.onSelect();
              }}
            >
              {item.label}
            </button>
          )}
        </For>
      </div>
    </>
  );
}
