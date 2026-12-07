import { Button as KButton } from "@kobalte/core/button";
import { Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { tv, type VariantProps } from "tailwind-variants";

export const button = tv({
  base: "inline-flex h-8 cursor-pointer items-center justify-center gap-2 rounded-sm border-0 px-3 text-ui font-medium no-underline whitespace-nowrap transition-[background-color,box-shadow,color] duration-(--motion-fast) ease-(--ease-out) hover:no-underline focus-visible:shadow-focus focus-visible:outline-none disabled:cursor-default data-disabled:pointer-events-none data-disabled:opacity-45 aria-disabled:cursor-not-allowed aria-disabled:opacity-55 [&_kbd]:border-transparent [&_kbd]:bg-transparent [&_kbd]:p-0 [&_kbd]:text-inherit [&_kbd]:opacity-70",
  variants: {
    variant: {
      default:
        "bg-raised text-fg shadow-[inset_0_0_0_1px_var(--color-border)] hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)]",
      primary: "bg-accent text-accent-on hover:bg-accent-hover disabled:bg-hover disabled:text-meta",
      ghost: "bg-transparent text-muted hover:bg-hover hover:text-fg",
      danger:
        "bg-raised text-s-failed-ink shadow-[inset_0_0_0_1px_var(--color-s-failed-line)] hover:bg-s-failed-soft",
    },
    small: { true: "h-7 px-2.5 text-sm max-phone:h-9" },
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
        data-component="button"
        data-variant={props.variant ?? "default"}
        data-small={props.small ? "true" : undefined}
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
