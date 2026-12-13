import { omit } from "solid-js";
import type { JSX } from "@solidjs/web";

const keepMountedClass =
  "[&::details-content]:[content-visibility:visible] [&:not([open])::details-content]:overflow-hidden [&:not([open])::details-content]:h-0";

/**
 * A native `<details>` disclosure; extra attributes pass through to it.
 * `keepMounted` lays a closed body out at zero height.
 * @primitive Collapsible
 */
export function Collapsible(
  props: JSX.DetailsHtmlAttributes<HTMLDetailsElement> & {
    summary: JSX.Element;
    summaryClass?: string;
    keepMounted?: boolean;
  },
) {
  const rest = omit(props, "summary", "summaryClass", "children", "keepMounted", "class");
  return (
    <details {...rest} class={[props.keepMounted && keepMountedClass, props.class]} data-component="collapsible">
      <summary data-part="summary" class={["cursor-pointer", props.summaryClass]}>{props.summary}</summary>
      <div data-part="body" class="grid grid-cols-[minmax(0,1fr)]">
        {props.children}
      </div>
    </details>
  );
}
