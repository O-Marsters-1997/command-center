import { ToggleGroup as KToggleGroup } from "@kobalte/core/toggle-group";
import { For } from "solid-js";

export type ToggleOption = { value: string; label: string };

export type ToggleGroupProps = {
  /** Names the group for assistive technology. */
  label: string;
  options: ToggleOption[];
  value: string;
  onChange?: (value: string) => void;
};

/**
 * A segmented control that holds exactly one choice at a time.
 * @primitive ToggleGroup
 */
export function ToggleGroup(props: ToggleGroupProps) {
  return (
    <KToggleGroup
      data-component="toggle-group"
      class="inline-flex gap-0.5 rounded-sm bg-hover p-0.5"
      aria-label={props.label}
      multiple={false}
      value={props.value}
      onChange={(value) => {
        if (value) props.onChange?.(value);
      }}
    >
      <For each={props.options}>
        {(option) => (
          <KToggleGroup.Item
            value={option.value}
            class="h-[26px] cursor-pointer rounded-xs border-0 bg-transparent px-2.5 font-medium whitespace-nowrap text-muted hover:text-fg focus-visible:shadow-focus data-pressed:bg-raised data-pressed:text-fg data-pressed:shadow-[0_0_0_1px_var(--color-border),0_1px_2px_oklch(0.2_0.01_90/0.05)]"
          >
            {option.label}
          </KToggleGroup.Item>
        )}
      </For>
    </KToggleGroup>
  );
}
