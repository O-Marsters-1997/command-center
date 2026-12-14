export const railHidden = "min-phone:group-data-[collapsed]/app:hidden";

export const railText = "min-phone:group-data-[collapsed]/app:sr-only";

const railFocus = "focus-visible:shadow-focus focus-visible:outline-none";

export const railRow = [
  "relative grid grid-cols-[14px_minmax(0,1fr)_auto] grid-rows-[18px_16px] items-center gap-x-2 rounded-sm px-2 py-[5px] text-fg-2 no-underline",
  "hover:bg-hover aria-[current=page]:bg-selected aria-[current=page]:text-fg",
  "max-phone:grid-rows-[20px_18px] max-phone:px-2.5 max-phone:py-2 max-phone:text-md",
  "min-phone:group-data-[collapsed]/app:flex min-phone:group-data-[collapsed]/app:h-(--row-h) min-phone:group-data-[collapsed]/app:justify-center min-phone:group-data-[collapsed]/app:p-0",
  railFocus,
].join(" ");

export const railTitle = "min-w-0 truncate";

export const railTrail =
  "flex items-center gap-1.5 text-sm tabular-nums text-meta min-phone:group-data-[collapsed]/app:absolute min-phone:group-data-[collapsed]/app:top-1.5 min-phone:group-data-[collapsed]/app:right-2.5";

export const railFeature = `col-[2/-1] row-2 truncate text-sm text-meta ${railHidden}`;

export const railSeeAll = [
  "flex h-(--row-h) items-center rounded-sm px-2 text-sm text-muted no-underline hover:bg-hover hover:text-fg",
  "max-phone:h-11 focus-visible:shadow-focus focus-visible:outline-none",
  railHidden,
].join(" ");

export const railGroupHead = [
  "flex h-(--row-h) cursor-pointer list-none items-center gap-1.5 rounded-sm px-2 text-sm font-medium text-muted",
  "hover:text-fg max-phone:h-11 [&::-webkit-details-marker]:hidden",
  "min-phone:group-data-[collapsed]/app:pointer-events-none min-phone:group-data-[collapsed]/app:mx-3 min-phone:group-data-[collapsed]/app:h-[9px] min-phone:group-data-[collapsed]/app:rounded-none min-phone:group-data-[collapsed]/app:border-t min-phone:group-data-[collapsed]/app:border-border-soft min-phone:group-data-[collapsed]/app:p-0 min-phone:group-data-[collapsed]/app:[&>*]:hidden",
  "min-phone:group-data-[collapsed]/app:group-first/rg:border-t-0",
].join(" ");

const link = [
  "flex w-full items-center gap-2.5 rounded-sm px-2 no-underline hover:bg-hover hover:text-fg hover:no-underline",
  "aria-[current=page]:bg-selected aria-[current=page]:text-fg aria-[current=page]:[&_svg]:text-fg",
  "max-phone:h-11 max-phone:text-md",
  "min-phone:group-data-[collapsed]/app:justify-center min-phone:group-data-[collapsed]/app:p-0",
  railFocus,
].join(" ");

export const navLink = `${link} h-[30px] font-medium text-fg-2 [&_svg]:text-icon`;

export const footLink = `${link} h-7 cursor-pointer border-0 bg-transparent text-left font-normal text-muted [&_svg]:text-icon`;

export const navCount = (warn: boolean) =>
  ["ml-auto text-sm font-normal whitespace-nowrap tabular-nums", warn ? "text-s-failed-ink" : "text-meta", railHidden].join(
    " ",
  );

export const scopeSummary = [
  "flex h-8 min-w-0 cursor-pointer list-none items-center gap-2 rounded-sm px-1.5 font-semibold text-fg",
  "hover:bg-hover group-open/scope:bg-hover [&::-webkit-details-marker]:hidden",
  "min-phone:group-data-[collapsed]/app:justify-center min-phone:group-data-[collapsed]/app:px-0",
  railFocus,
].join(" ");

export const railSearch = [
  "mx-2 mb-2 flex h-[30px] w-[calc(100%-16px)] cursor-pointer items-center gap-2 rounded-sm border-0 bg-raised px-2 text-left text-meta",
  "shadow-[inset_0_0_0_1px_var(--color-border-soft)] hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)]",
  "min-phone:group-data-[collapsed]/app:mx-auto min-phone:group-data-[collapsed]/app:w-8 min-phone:group-data-[collapsed]/app:justify-center min-phone:group-data-[collapsed]/app:p-0",
  railFocus,
].join(" ");

export const scopeList =
  "absolute top-[calc(var(--row-h)+2px)] left-0 z-20 w-max min-w-[200px] max-w-[360px] rounded-sm bg-overlay p-1 shadow-overlay";

export const scopeTitle = "px-2 pt-1.5 pb-1 text-xs leading-[1.55] text-meta";

export const scopeSeparator = "mx-1.5 my-1 h-px bg-border-soft";

export const scopeLink =
  "flex h-(--row-h) items-center gap-2.5 rounded-xs px-2 whitespace-nowrap text-fg no-underline hover:bg-hover aria-[current=true]:bg-selected max-phone:min-h-(--hit-min)";
