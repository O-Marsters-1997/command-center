import { omit } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "./tv";

export const field = tv({
  base: "h-8 min-w-0 rounded-sm border-0 bg-raised px-2.5 text-sm text-fg caret-accent shadow-hairline-inset transition-shadow duration-(--motion-fast) ease-(--ease-out) placeholder:text-muted hover:shadow-hairline-inset-strong focus-visible:shadow-[inset_0_0_0_1px_var(--color-accent-line),var(--shadow-focus)]",
});

export const range = tv({ base: "range h-4 min-w-0 cursor-pointer bg-transparent" });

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
  type?: "text" | "range";
  min?: number;
  max?: number;
  "aria-label"?: string;
  "data-key"?: string;
  onInput?: JSX.EventHandlerUnion<HTMLInputElement, InputEvent>;
  onChange?: JSX.EventHandlerUnion<HTMLInputElement, Event>;
  onFocus?: JSX.EventHandlerUnion<HTMLInputElement, FocusEvent>;
  onKeyDown?: JSX.EventHandlerUnion<HTMLInputElement, KeyboardEvent>;
};

/**
 * A single-line text field, or a slider with `type="range"`. Checkboxes, radios and hidden fields stay raw inputs.
 * @primitive Input
 */
export function Input(props: InputProps) {
  const rest = omit(props, "class");
  return <input type="text" {...rest} data-component="input" class={(props.type === "range" ? range : field)({ class: props.class })} />;
}
