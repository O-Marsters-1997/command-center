import { Button as KButton } from "@kobalte/core/button";
import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv, type VariantProps } from "tailwind-variants";

export const button = tv({
  base: "inline-flex items-center justify-center gap-1.5 h-7 px-2.5 border border-border rounded-sm bg-surface text-fg text-sm font-medium no-underline whitespace-nowrap shadow-[0_1px_0_var(--color-shadow-hairline)] transition-[background,border-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-surface-2 hover:no-underline active:bg-surface-3 focus-visible:shadow-focus data-disabled:opacity-45 data-disabled:pointer-events-none aria-disabled:opacity-55 aria-disabled:cursor-not-allowed max-[759px]:h-auto max-[759px]:min-h-(--hit-min)",
  variants: {
    variant: {
      default: "",
      primary:
        "border-transparent bg-accent text-accent-on shadow-[inset_0_1px_0_var(--color-sheen)] hover:bg-accent-hover active:bg-accent-hover [&_kbd]:border-transparent [&_kbd]:bg-sheen-strong [&_kbd]:text-inherit",
      ghost:
        "border-transparent bg-transparent text-muted shadow-none hover:bg-surface-2 hover:text-fg",
      danger:
        "hover:border-[color-mix(in_oklab,var(--color-s-failed),var(--color-surface)_60%)] hover:bg-[color-mix(in_oklab,var(--color-s-failed),var(--color-surface)_90%)] hover:text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_22%)]",
    },
    small: { true: "h-6 px-2 text-xs" },
  },
  defaultVariants: { variant: "default" },
});

export type ButtonProps = VariantProps<typeof button> & {
  class?: string;
  type?: "button" | "submit";
  disabled?: boolean;
  /** Marks the button invalid and shows this text beside it as an alert. */
  error?: string;
  onClick?: () => void;
  children?: JSX.Element;
};

/**
 * The house button, with an inline error message slot.
 * @primitive Button
 */
export function Button(props: ButtonProps) {
  return (
    <>
      <KButton
        type={props.type ?? "button"}
        class={button({ variant: props.variant, small: props.small, class: props.class })}
        disabled={props.disabled}
        aria-invalid={props.error ? "true" : undefined}
        onClick={() => props.onClick?.()}
      >
        {props.children}
      </KButton>
      <Show when={props.error}>
        <span role="alert" data-glyph="failed" class="ml-2 text-xs">
          {props.error}
        </span>
      </Show>
    </>
  );
}
