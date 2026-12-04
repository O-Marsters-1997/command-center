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

export const navList = "flex flex-none flex-col gap-[2px] px-2 py-1";

export const navLink =
  "flex min-h-[28px] items-center gap-2 rounded-sm px-2 font-medium text-fg-2 no-underline hover:bg-surface-2 hover:no-underline aria-[current=page]:bg-surface-3 aria-[current=page]:text-fg max-[759px]:min-h-(--hit-min) min-[760px]:group-data-[collapsed]/app:justify-center min-[760px]:group-data-[collapsed]/app:p-0 [&_svg]:text-muted";

export const navLabel = "min-[760px]:group-data-[collapsed]/app:sr-only";

export const navCount = tv({
  base: "ml-auto text-xs font-normal whitespace-nowrap min-[760px]:group-data-[collapsed]/app:hidden",
  variants: { warn: { true: "text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_15%)]", false: "text-meta" } },
  defaultVariants: { warn: false },
});

export const scopeMenu = "relative mx-2 flex-none min-[760px]:group-data-[collapsed]/app:hidden";

export const scopeSummary =
  "flex min-h-7 cursor-pointer list-none items-center gap-2 rounded-sm px-2 text-sm font-medium text-fg-2 hover:bg-surface-3 [&::-webkit-details-marker]:hidden after:mr-[2px] after:ml-auto after:size-[6px] after:rotate-45 after:border-r-[1.5px] after:border-b-[1.5px] after:border-solid after:border-meta after:content-['']";

export const scopeList = "absolute inset-x-0 top-8 z-20 flex flex-col gap-0.5 rounded-lg bg-surface p-1 shadow-float";

export const scopeLink = railLink({ class: "text-fg aria-[current=true]:bg-surface-2" });

export const scopeCount = "ml-auto inline-flex items-center gap-2 text-xs font-normal whitespace-nowrap text-meta";
