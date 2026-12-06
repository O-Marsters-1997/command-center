import { ToggleButton as KToggleButton } from "@kobalte/core/toggle-button";
import type { JSX } from "@solidjs/web";

export type ToggleButtonProps = {
  pressed: boolean;
  disabled?: boolean;
  onChange?: (pressed: boolean) => void;
  children?: JSX.Element;
};

/**
 * A button that stays pressed until pressed again.
 * @primitive ToggleButton
 */
export function ToggleButton(props: ToggleButtonProps) {
  return (
    <KToggleButton
      data-component="toggle-button"
      class="inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-sm border border-border bg-surface px-2.5 text-sm font-medium text-fg hover:bg-surface-2 focus-visible:shadow-focus data-disabled:opacity-45 data-pressed:bg-surface-3"
      pressed={props.pressed}
      disabled={props.disabled ?? false}
      onChange={(pressed) => props.onChange?.(pressed)}
    >
      {props.children}
    </KToggleButton>
  );
}
