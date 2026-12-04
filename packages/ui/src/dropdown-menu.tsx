import { DropdownMenu as Primitive } from "@kobalte/core/dropdown-menu";
import { For } from "solid-js";
import { button } from "./button.tsx";

export type MenuItem = { label: string; onSelect: () => void };

/**
 * A button that opens a list of actions.
 * @primitive DropdownMenu
 */
export function DropdownMenu(props: { label: string; items: MenuItem[] }) {
  return (
    <Primitive>
      <Primitive.Trigger class={button()}>{props.label}</Primitive.Trigger>
      <Primitive.Portal>
        <Primitive.Content class="z-50 flex flex-col gap-0.5 rounded-sm border border-border bg-surface p-1 shadow-overlay">
          <For each={props.items}>
            {(item) => (
              <Primitive.Item
                class={button({
                  variant: "ghost",
                  class: "justify-start data-highlighted:bg-surface-2 data-highlighted:text-fg",
                })}
                onSelect={() => item.onSelect()}
              >
                {item.label}
              </Primitive.Item>
            )}
          </For>
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive>
  );
}
