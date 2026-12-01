export const composer = [
  "mb-3 flex flex-col gap-2 rounded-xl bg-surface pt-3 pr-3 pb-2 pl-4 shadow-float",
  "focus-within:shadow-[var(--shadow-float),var(--shadow-focus)]",
  "[&_textarea]:min-h-11 [&_textarea]:w-full [&_textarea]:resize-none [&_textarea]:border-0 [&_textarea]:bg-transparent [&_textarea]:py-0.5 [&_textarea]:text-md [&_textarea]:leading-[1.6]",
  "[&_textarea:focus-visible]:shadow-none",
].join(" ");

export const composerBar = "flex flex-none flex-wrap items-center gap-2";

export const composerChip = "rounded-sm bg-border-soft px-2 py-1 font-mono text-xs text-muted";

export const sep = "mx-1 h-3.5 w-px bg-border";

export const picker = [
  "relative inline-flex h-[26px] flex-none items-center gap-[5px] rounded-sm px-2 text-sm font-medium whitespace-nowrap text-muted",
  "hover:bg-border-soft focus-within:shadow-focus",
  "has-[select]:after:-mt-[3px] has-[select]:after:size-[5px] has-[select]:after:pointer-events-none has-[select]:after:rotate-45 has-[select]:after:border-r-[1.5px] has-[select]:after:border-b-[1.5px] has-[select]:after:border-current",
  "[&_select]:h-full [&_select]:cursor-pointer [&_select]:appearance-none [&_select]:border-0 [&_select]:bg-transparent [&_select]:p-0 [&_select]:text-[inherit] [&_select]:[font:inherit]",
].join(" ");

export const launchHead = "flex flex-none items-center gap-2 border-b border-border-soft px-[18px] py-3";

export const launchForm = "flex min-h-0 flex-1 flex-col";

export const launchFoot = "flex-none border-t border-border-soft px-[18px] py-3";

export const launchSection = "mb-4";

export const launchSectionTitle =
  "mb-1.5 text-sm font-medium [&_.text-muted]:ml-1.5 [&_.text-muted]:text-xs [&_.text-muted]:font-normal max-[760px]:[&_.text-muted]:hidden";

export const launchFlight =
  "text-sm text-fg-2 [&_summary]:cursor-pointer [&_ul]:mt-1.5 [&_ul]:grid [&_ul]:gap-0.5 [&_ul]:list-none [&_ul]:p-0 [&_li]:flex [&_li]:min-h-8 [&_li]:items-center [&_li]:gap-2.5 [&_li]:px-2";

export const launchActions =
  "flex justify-end gap-1.5 max-[760px]:[&_:is(a,button)]:min-h-10 max-[760px]:[&_:is(a,button)]:flex-1";

export const pendingMark = "text-muted";
