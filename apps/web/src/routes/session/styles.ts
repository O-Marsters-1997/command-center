const btn =
  "inline-flex h-8 cursor-pointer items-center justify-center gap-2 rounded-sm border-0 px-3 font-medium whitespace-nowrap no-underline transition-colors duration-(--motion-fast) ease-out focus-visible:shadow-focus focus-visible:outline-none disabled:cursor-default";

export const btnPrimary = `${btn} bg-accent text-accent-on hover:bg-accent-hover disabled:bg-hover disabled:text-meta`;

export const btnSecondary = `${btn} bg-raised text-fg shadow-[inset_0_0_0_1px_var(--color-border)] hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)]`;

export const btnQuiet = `${btn} bg-transparent text-muted hover:bg-hover hover:text-fg`;

export const iconBtn =
  "inline-grid size-[30px] flex-none cursor-pointer place-items-center rounded-sm border-0 bg-transparent text-muted no-underline hover:bg-hover hover:text-fg focus-visible:shadow-focus focus-visible:outline-none aria-expanded:bg-hover aria-expanded:text-fg max-phone:size-9";

export const prose = "max-w-[70ch] text-read leading-read text-pretty text-fg";

export const toolRow = "flex h-[22px] min-w-0 items-center gap-2 text-[12.5px] text-muted";

export const toolVerb = "min-w-[3.6em] flex-none";

export const toolTarget = "min-w-0 flex-1 truncate font-mono text-xs max-phone:text-[11px]";

export const toolMeta = "flex-none font-mono text-[11px] tabular-nums text-meta";

export const toolRule = "ml-1.5 border-l border-border-soft pl-[9px]";

export const raisedCard = "rounded-lg bg-raised shadow-raised";
