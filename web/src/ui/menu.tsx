import { DropdownMenu } from "@kobalte/core/dropdown-menu";
import { For } from "solid-js";
import { button } from "./button.tsx";

export type MenuItem = { label: string; onSelect: () => void };

/** A button that opens a list of actions, per https://kobalte.dev/docs/core/components/dropdown-menu @primitive DropdownMenu */
export function Menu(props: { label: string; items: MenuItem[] }) {
  return (
    <DropdownMenu>
      <DropdownMenu.Trigger class={button()}>{props.label}</DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content class="z-50 flex flex-col gap-0.5 rounded-sm border border-border bg-surface p-1 shadow-overlay">
          <For each={props.items}>
            {(item) => (
              <DropdownMenu.Item
                class={button({
                  variant: "ghost",
                  class: "justify-start data-highlighted:bg-surface-2 data-highlighted:text-fg",
                })}
                onSelect={() => item.onSelect()}
              >
                {item.label}
              </DropdownMenu.Item>
            )}
          </For>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu>
  );
}
