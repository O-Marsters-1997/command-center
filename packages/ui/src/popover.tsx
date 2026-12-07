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
          data-part="panel"
          class={["z-40 w-[min(24rem,calc(100vw-2rem))] rounded-sm bg-overlay p-1 text-fg shadow-overlay", props.class]}
        >
          <div class="p-2">{props.children}</div>
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive>
  );
}
