import { Icon } from "./icon.tsx";

/**
 * A link to a pull request, shown as its number.
 * @primitive PrChip
 */
export function PRChip(props: { href: string; label: string }) {
  return (
    <a
      data-component="pr-chip"
      class="inline-flex h-[22px] items-center gap-1 rounded-sm bg-raised px-[7px] text-sm text-fg-2 tabular-nums no-underline shadow-[inset_0_0_0_1px_var(--color-border)] transition-[box-shadow] duration-(--motion-fast) ease-(--ease-out) hover:text-fg hover:no-underline hover:shadow-[inset_0_0_0_1px_var(--color-border-strong)]"
      href={props.href}
      target="_blank"
      rel="noopener"
    >
      <Icon name="pr" class="size-[13px]" />
      {props.label}
    </a>
  );
}
