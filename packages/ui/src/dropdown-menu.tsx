import { DropdownMenu as Primitive } from "@kobalte/core/dropdown-menu";
import { For, Show } from "solid-js";
import { button } from "./button.tsx";
import { Icon, type IconName } from "./icon.tsx";

export type MenuItem = {
  label: string;
  onSelect: () => void;
  disabled?: boolean;
  /** Shown beside the label, such as why the item is unavailable. */
  hint?: string;
  /** Items with different groups are split by a separator. */
  group?: string;
};

/**
 * A button that opens a list of actions. With an icon, the label names the icon-only trigger.
 * @primitive DropdownMenu
 */
export function DropdownMenu(props: {
  label: string;
  items: MenuItem[];
  icon?: IconName;
  triggerClass?: string;
  /** Names the trigger for the design check; defaults to "dropdown-menu". */
  component?: string;
  chevron?: boolean;
}) {
  return (
    <Primitive>
      <Primitive.Trigger data-component={props.component ?? "dropdown-menu"} class={props.triggerClass ?? button()} aria-label={props.icon ? props.label : undefined}>
        <Show
          when={props.icon}
          fallback={
            <>
              {props.label}
              <Show when={props.chevron}>
                <Icon name="down" class="ml-1 inline text-meta" />
              </Show>
            </>
          }
        >
          {(name) => <Icon name={name()} />}
        </Show>
      </Primitive.Trigger>
      <Primitive.Portal>
        <Primitive.Content class="z-50 flex min-w-56 flex-col gap-px rounded-sm bg-overlay p-1 shadow-overlay">
          <For each={props.items}>
            {(item, i) => (
              <>
                <Show when={i() > 0 && item.group !== props.items[i() - 1]?.group}>
                  <Primitive.Separator class="my-1 border-0 border-t border-border-soft" />
                </Show>
                <Primitive.Item
                  class="flex h-8 cursor-pointer items-center gap-3 rounded-sm px-2 text-fg outline-none data-disabled:cursor-default data-disabled:text-meta data-highlighted:bg-hover"
                  disabled={item.disabled ?? false}
                  onSelect={() => item.onSelect()}
                >
                  <span class="flex-1">{item.label}</span>
                  <Show when={item.hint}>
                    <span class="text-sm text-meta">{item.hint}</span>
                  </Show>
                </Primitive.Item>
              </>
            )}
          </For>
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive>
  );
}
