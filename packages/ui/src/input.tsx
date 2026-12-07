import { omit } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const field = tv({
  base: "min-h-[30px] min-w-0 rounded-sm border border-border bg-surface px-3 text-sm text-fg caret-accent transition-[border-color,box-shadow] duration-(--motion-fast) ease-(--ease-out) placeholder:text-muted focus-visible:border-accent-line focus-visible:shadow-[0_0_0_3px_var(--color-accent-soft)]",
});

export type InputProps = {
  class?: string;
  id?: string;
  name?: string;
  value?: string;
  placeholder?: string;
  required?: boolean;
  disabled?: boolean;
  maxlength?: string;
  autocomplete?: "off";
  "aria-label"?: string;
  "data-key"?: string;
  onInput?: JSX.EventHandlerUnion<HTMLInputElement, InputEvent>;
  onFocus?: JSX.EventHandlerUnion<HTMLInputElement, FocusEvent>;
  onKeyDown?: JSX.EventHandlerUnion<HTMLInputElement, KeyboardEvent>;
};

/**
 * A single-line text field. Checkboxes, radios and hidden fields stay raw inputs.
 * @primitive Input
 */
export function Input(props: InputProps) {
  const rest = omit(props, "class");
  return <input type="text" {...rest} data-component="input" class={field({ class: props.class })} />;
}
