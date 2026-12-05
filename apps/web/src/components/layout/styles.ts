const collapsed = "min-phone:group-data-[collapsed]/app";

export const railHidden = `${collapsed}:hidden`;

export const railText = `${collapsed}:sr-only`;

const railFocus = "focus-visible:shadow-focus focus-visible:outline-none";

export const railRow = [
  "flex min-h-11 flex-col justify-center rounded-sm px-2 text-fg-2 no-underline hover:bg-selected hover:text-fg",
  "aria-[current=page]:bg-selected aria-[current=page]:text-fg",
  "max-phone:min-h-(--hit-min)",
  `${collapsed}:min-h-(--row-h) ${collapsed}:items-center ${collapsed}:px-0`,
  railFocus,
].join(" ");

export const railTitleLine = "flex min-w-0 items-center gap-2 text-sm [&_.glyph]:flex-none";

export const railTitle = "min-w-0 flex-1 truncate";

export const railTrail = `flex-none font-mono text-xs tabular-nums text-meta ${railHidden}`;

export const railFeature = `truncate pl-[18px] text-xs text-meta ${railHidden}`;

export const railGroupHead = [
  "flex min-h-(--row-h) cursor-pointer list-none items-center gap-2 rounded-sm px-2 text-xs font-medium text-muted",
  "hover:bg-selected [&::-webkit-details-marker]:hidden",
  railHidden,
].join(" ");

export const navLink = [
  "flex min-h-(--row-h) items-center gap-2 rounded-sm px-2 font-medium text-fg-2 no-underline hover:bg-selected hover:no-underline",
  "aria-[current=page]:bg-selected aria-[current=page]:text-fg max-phone:min-h-(--hit-min) [&_svg]:text-muted",
  `${collapsed}:justify-center ${collapsed}:p-0`,
  railFocus,
].join(" ");

export const navCount = (warn: boolean) =>
  [
    "ml-auto text-xs font-normal whitespace-nowrap",
    warn ? "text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_15%)]" : "text-meta",
    railHidden,
  ].join(" ");

export const scopeSummary = [
  "flex min-h-(--row-h) cursor-pointer list-none items-center gap-2 rounded-sm px-2 text-sm font-semibold text-fg",
  "hover:bg-selected [&::-webkit-details-marker]:hidden",
  `${collapsed}:justify-center ${collapsed}:px-0`,
  railFocus,
].join(" ");

export const scopeList =
  "absolute inset-x-0 top-[calc(var(--row-h)+2px)] z-20 flex flex-col gap-0.5 rounded-lg bg-raised p-1 shadow-raised";

export const scopeLink =
  "flex min-h-(--row-h) items-center gap-2 rounded-sm px-2 text-sm text-fg no-underline hover:bg-selected aria-[current=true]:bg-selected max-phone:min-h-(--hit-min)";
