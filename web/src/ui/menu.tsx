import { createUniqueId, For } from "solid-js";
import { button } from "./button.tsx";

export type MenuItem = { label: string; onSelect: () => void };

export function Menu(props: { label: string; items: MenuItem[] }) {
  const id = createUniqueId();
  const anchor = `--menu-${id}`;
  let popover!: HTMLDivElement;

  return (
    <>
      <button type="button" class={button()} popovertarget={id} style={{ "anchor-name": anchor }}>
        {props.label}
      </button>
      <div id={id} ref={popover} popover class="menu" style={{ "--anchor": anchor }}>
        <For each={props.items}>
          {(item) => (
            <button
              type="button"
              class={button({ variant: "ghost" })}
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
