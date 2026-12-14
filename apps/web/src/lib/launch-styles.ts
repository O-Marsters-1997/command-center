export const composer = [
  "flex flex-col gap-2 rounded-lg bg-surface pt-3 pr-3 pb-2 pl-4 shadow-raised",
  "focus-within:shadow-[var(--shadow-raised),var(--shadow-focus)]",
  "[&_textarea]:min-h-11 [&_textarea]:w-full [&_textarea]:resize-none [&_textarea]:border-0 [&_textarea]:bg-transparent [&_textarea]:py-0.5 [&_textarea]:text-md [&_textarea]:leading-[1.6]",
  "[&_textarea:focus-visible]:shadow-none",
].join(" ");

export const composerBar = "flex flex-none flex-wrap items-center gap-2";

export const composerChip = "inline-flex items-center gap-1 rounded-xs px-1.5 py-0.5 font-mono text-xs text-muted ring-1 ring-inset ring-border [&_svg]:size-3";

export const picker = [
  "relative inline-flex h-[26px] flex-none items-center gap-[5px] rounded-sm px-2 text-sm font-medium whitespace-nowrap text-muted",
  "hover:bg-border-soft focus-within:shadow-focus",
].join(" ");

export const launchHead = "flex flex-none items-center gap-2 border-b border-border-soft px-[18px] py-3";

export const launchForm = "flex min-h-0 flex-1 flex-col";

export const launchFoot = "flex-none border-t border-border-soft px-[18px] py-3";

export const launchSection = "mb-4";

export const launchSectionTitle =
  "mb-1.5 text-sm font-medium [&_.text-muted]:ml-1.5 [&_.text-muted]:text-xs [&_.text-muted]:font-normal max-phone:[&_.text-muted]:hidden";

export const launchActions =
  "flex justify-end gap-1.5 max-phone:[&_:is(a,button)]:min-h-10 max-phone:[&_:is(a,button)]:flex-1";

export const launchFlight =
  "text-sm text-fg-2 [&_summary]:cursor-pointer [&_ul]:mt-1.5 [&_ul]:grid [&_ul]:gap-0.5 [&_ul]:list-none [&_ul]:p-0 [&_li]:flex [&_li]:min-h-8 [&_li]:items-center [&_li]:gap-2.5 [&_li]:px-2";

export const dlgHead = "flex h-[46px] flex-none items-center gap-2 pt-4 pr-4 pb-0 pl-5";

export const dlgBody = "flex flex-col gap-4 px-5 pt-3.5 pb-4 text-ui leading-[1.55] text-fg-2";

export const dlgFoot =
  "flex flex-none items-center justify-end gap-2 border-t border-border-soft px-5 py-4 max-phone:flex-wrap max-phone:[&_:is(a,button)]:min-h-11 max-phone:[&_:is(a,button)]:flex-1";

export const dlgSectionTitle = "mb-1.5 flex items-baseline gap-2 text-xs/[1.55] font-[590] text-fg-2";

export const dlgFlight = [
  "[&_summary]:flex [&_summary]:text-sm/[1.55] [&_summary]:min-h-7 [&_summary]:cursor-pointer [&_summary]:list-none [&_summary]:items-center [&_summary]:gap-1.5 [&_summary]:font-medium [&_summary::-webkit-details-marker]:hidden",
  "[&_summary_svg]:size-3 [&_summary_svg]:text-meta [&[open]_summary_svg]:rotate-90",
  "[&_ul]:m-0 [&_ul]:list-none [&_ul]:p-0 [&_li]:flex [&_li]:min-h-8 [&_li]:items-center [&_li]:gap-2.5 [&_li]:px-3",
].join(" ");

export const pendingMark = "text-muted";
