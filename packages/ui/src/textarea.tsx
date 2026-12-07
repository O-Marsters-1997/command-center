import { omit } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const textarea = tv({
  base: "min-h-20 w-full resize-y rounded-sm border border-border-strong bg-canvas p-2 text-sm text-fg caret-accent placeholder:text-muted focus-visible:border-accent",
});

export type TextareaProps = {
  class?: string;
  id?: string;
  name?: string;
  value?: string;
  placeholder?: string;
  required?: boolean;
  autofocus?: boolean;
  rows?: number | string;
  "aria-label"?: string;
  "data-key"?: string;
  onInput?: JSX.EventHandlerUnion<HTMLTextAreaElement, InputEvent>;
};

/**
 * A multi-line text field.
 * @primitive Textarea
 */
export function Textarea(props: TextareaProps) {
  const rest = omit(props, "class");
  return <textarea {...rest} data-component="textarea" class={textarea({ class: props.class })} />;
}
