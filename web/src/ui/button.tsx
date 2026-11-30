import type { JSX } from "@solidjs/web";

export function Button(props: {
  variant?: "primary" | "ghost" | "danger";
  small?: boolean;
  class?: string;
  type?: "button" | "submit";
  disabled?: boolean;
  onClick?: () => void;
  children?: JSX.Element;
}) {
  return (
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
      onClick={() => props.onClick?.()}
    >
      {props.children}
    </button>
  );
}
