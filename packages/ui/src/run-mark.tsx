import type { JSX } from "@solidjs/web";

/**
 * A rule that starts a run in a transcript, labelled on its left.
 * @primitive RunMark
 */
export function RunMark(props: { children: JSX.Element }) {
  return (
    <div data-component="run-mark" class="flex items-center gap-2.5 text-sm font-medium text-meta after:h-px after:flex-1 after:bg-border-soft after:content-['']">
      <span>{props.children}</span>
    </div>
  );
}
