import { tv } from "tailwind-variants";

export const railHeading = "mx-2 mb-1 text-xs font-medium text-muted";

export const railNote = "px-2 text-xs text-muted";

export const failedInk = "text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_12%)]";

export const railLink = tv({
  base: "relative flex min-h-[30px] items-center gap-2 rounded-sm px-2 text-sm text-muted no-underline hover:bg-surface-3 hover:text-fg-2 aria-[current=page]:bg-surface aria-[current=page]:text-fg aria-[current=page]:shadow-[0_0_0_1px_var(--color-accent-line),0_0_0_3px_var(--color-accent-soft)] max-[759px]:min-h-(--hit-min) [&_.glyph]:flex-none",
  variants: {
    kind: {
      plain: "",
      working: "pl-[23px] text-fg-2",
      waiting: "min-h-[28px] pl-[23px]",
      card: "static min-h-0 p-0 font-medium text-fg after:absolute after:inset-0 after:rounded-lg after:content-[''] hover:bg-transparent hover:text-fg focus-visible:shadow-none aria-[current=page]:bg-transparent aria-[current=page]:shadow-none",
    },
  },
  defaultVariants: { kind: "plain" },
});

export const railTitle = "min-w-0 flex-1 truncate";

export const railMeta = "order-3 flex-none font-mono text-xs tabular-nums text-meta";

export const sidebarItem =
  "flex min-h-[28px] items-center gap-2 rounded-sm px-2 font-medium text-fg-2 hover:bg-surface-2 max-[759px]:hidden min-[760px]:group-data-[collapsed]/app:justify-center min-[760px]:group-data-[collapsed]/app:p-0";
