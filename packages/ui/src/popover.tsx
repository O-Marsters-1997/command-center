import { Popover as Primitive } from "@kobalte/core/popover";
import type { JSX } from "@solidjs/web";

/**
 * A button that opens a floating panel of content.
 * @primitive Popover
 */
export function Popover(props: {
  trigger: JSX.Element;
  label: string;
  triggerId?: string;
  triggerClass?: string;
  class?: string;
  children?: JSX.Element;
}) {
  return (
    <Primitive>
      <Primitive.Trigger data-component="popover" id={props.triggerId} class={props.triggerClass} aria-label={props.label}>
        {props.trigger}
      </Primitive.Trigger>
      <Primitive.Portal>
        <Primitive.Content
          class={[
            "z-40 w-[min(24rem,calc(100vw-2rem))] rounded-lg border border-border bg-surface p-3 text-fg shadow-overlay",
            props.class,
          ]}
        >
          {props.children}
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive>
  );
}
