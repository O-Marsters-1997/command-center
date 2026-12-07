import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";

type FieldProps = {
  label: string;
  for?: string;
  help?: string;
  class?: string;
  children?: JSX.Element;
};

/**
 * A labelled form control with optional help text beneath it.
 * @primitive Field
 */
export function Field(props: FieldProps) {
  return (
    <div data-component="field" class={["flex flex-col gap-1.5", props.class]}>
      <label for={props.for} class="text-sm font-medium text-fg-2">
        {props.label}
      </label>
      {props.children}
      <Show when={props.help}>
        <span class="text-sm text-meta">{props.help}</span>
      </Show>
    </div>
  );
}
