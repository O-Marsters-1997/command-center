import type { JSX } from "@solidjs/web";
import { Icon, type IconName } from "./icon.tsx";

export const iconButton =
  "inline-grid size-[30px] flex-none cursor-pointer place-items-center rounded-sm border-0 bg-transparent text-muted no-underline transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg focus-visible:shadow-focus focus-visible:outline-none aria-haspopup:aria-expanded:bg-hover aria-haspopup:aria-expanded:text-fg aria-pressed:bg-hover aria-pressed:text-fg disabled:cursor-default disabled:opacity-50 disabled:hover:bg-transparent disabled:hover:text-muted max-phone:size-9";

/**
 * A square, label-less button for a bar or a card; `label` names it for assistive tech.
 * @primitive IconButton
 */
export function IconButton(props: {
  icon: IconName;
  label: string;
  title?: string;
  class?: string;
  popovertarget?: string;
  disabled?: boolean;
  onClick?: JSX.EventHandler<HTMLButtonElement, MouseEvent>;
}) {
  return (
    <button
      type="button"
      data-component="icon-button"
      class={[iconButton, props.class]}
      aria-label={props.label}
      title={props.title}
      popovertarget={props.popovertarget}
      disabled={props.disabled}
      onClick={(e) => props.onClick?.(e)}
    >
      <Icon name={props.icon} />
    </button>
  );
}
