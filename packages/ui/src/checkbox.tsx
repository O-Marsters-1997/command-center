import { Checkbox as KCheckbox } from "@kobalte/core/checkbox";

export type CheckboxProps = {
  label: string;
  checked: boolean;
  indeterminate?: boolean;
  /** Keeps the label for assistive technology only. */
  hideLabel?: boolean;
  disabled?: boolean;
  onChange?: (checked: boolean) => void;
};

/**
 * A tick box for one yes or no choice.
 * @primitive Checkbox
 */
export function Checkbox(props: CheckboxProps) {
  return (
    <KCheckbox
      class="inline-flex items-center gap-2 text-sm data-disabled:opacity-45"
      checked={props.checked}
      indeterminate={props.indeterminate ?? false}
      disabled={props.disabled ?? false}
      onChange={(checked) => props.onChange?.(checked)}
    >
      <KCheckbox.Input />
      <KCheckbox.Control class="inline-flex size-4 cursor-pointer items-center justify-center rounded-xs border border-border bg-surface data-checked:border-transparent data-checked:bg-accent data-checked:text-accent-on data-indeterminate:border-transparent data-indeterminate:bg-accent data-indeterminate:text-accent-on focus-within:shadow-focus">
        <KCheckbox.Indicator>
          <span class="-mt-px block h-2 w-1 rotate-45 border-r-[1.5px] border-b-[1.5px] border-current" />
        </KCheckbox.Indicator>
      </KCheckbox.Control>
      <KCheckbox.Label class={props.hideLabel ? "sr-only" : "cursor-pointer"}>{props.label}</KCheckbox.Label>
    </KCheckbox>
  );
}
