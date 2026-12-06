import { omit } from "solid-js";
import type { JSX } from "@solidjs/web";

/**
 * A native `<details>` disclosure; extra attributes pass through to it.
 * @primitive Collapsible
 */
export function Collapsible(
  props: JSX.DetailsHtmlAttributes<HTMLDetailsElement> & { summary: JSX.Element; summaryClass?: string },
) {
  const rest = omit(props, "summary", "summaryClass", "children");
  return (
    <details {...rest} data-component="collapsible">
      <summary data-part="summary" class={["cursor-pointer", props.summaryClass]}>{props.summary}</summary>
      {props.children}
    </details>
  );
}
