import { Switch as KSwitch } from "@kobalte/core/switch";

export type SwitchProps = {
  label: string;
  checked: boolean;
  disabled?: boolean;
  onChange?: (checked: boolean) => void;
};

/**
 * An on/off setting that takes effect at once.
 * @primitive Switch
 */
export function Switch(props: SwitchProps) {
  return (
    <KSwitch
      data-component="switch"
      class="inline-flex items-center gap-2 text-sm data-disabled:opacity-45"
      checked={props.checked}
      disabled={props.disabled ?? false}
      onChange={(checked) => props.onChange?.(checked)}
    >
      <KSwitch.Input />
      <KSwitch.Control class="inline-flex h-5 w-9 cursor-pointer items-center rounded-full border border-border bg-surface-3 p-0.5 transition-colors data-checked:border-transparent data-checked:bg-accent focus-within:shadow-focus">
        <KSwitch.Thumb class="size-3.5 rounded-full bg-surface shadow-hairline-raised transition-transform data-checked:translate-x-4" />
      </KSwitch.Control>
      <KSwitch.Label class="cursor-pointer">{props.label}</KSwitch.Label>
    </KSwitch>
  );
}
