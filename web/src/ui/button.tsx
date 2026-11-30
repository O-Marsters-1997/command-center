import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";

export function Button(props: {
  variant?: "primary" | "ghost" | "danger";
  small?: boolean;
  class?: string;
  type?: "button" | "submit";
  disabled?: boolean;
  error?: string;
  onClick?: () => void;
  children?: JSX.Element;
}) {
  return (
    <>
      <button
        type={props.type ?? "button"}
        class={[
          props.class,
          "btn",
          {
            "btn-primary": props.variant === "primary",
            "btn-ghost": props.variant === "ghost",
            "btn-danger": props.variant === "danger",
            "btn-sm": props.small,
          },
        ]}
        disabled={props.disabled}
        aria-invalid={props.error ? "true" : undefined}
        onClick={() => props.onClick?.()}
      >
        {props.children}
      </button>
      <Show when={props.error}>
        <span role="alert" data-glyph="failed" class="ml-2 text-xs">
          {props.error}
        </span>
      </Show>
    </>
  );
}
