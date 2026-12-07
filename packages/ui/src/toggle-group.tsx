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
      class="inline-flex rounded-sm border border-border bg-surface p-0.5"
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
            class="h-6 cursor-pointer rounded-xs border-0 bg-transparent px-2 text-xs text-muted hover:text-fg focus-visible:shadow-focus data-pressed:bg-surface-3 data-pressed:font-medium data-pressed:text-fg"
          >
            {option.label}
          </KToggleGroup.Item>
        )}
      </For>
    </KToggleGroup>
  );
}
