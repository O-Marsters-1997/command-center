import { Tooltip as Primitive } from "@kobalte/core/tooltip";
import type { JSX } from "@solidjs/web";

/**
 * A hint on a non-interactive element, opened by hover and by keyboard focus.
 * @primitive Tooltip
 */
export function Tooltip(props: { content: string; class?: string; children?: JSX.Element }) {
  return (
    <Primitive>
      <Primitive.Trigger as="span" data-component="tooltip" tabindex="0" class={["rounded-xs focus-visible:shadow-focus", props.class]}>
        {props.children}
      </Primitive.Trigger>
      <Primitive.Portal>
        <Primitive.Content class="z-50 max-w-64 rounded-sm bg-ink px-2 py-1 text-xs text-canvas shadow-overlay">
          {props.content}
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive>
  );
}
