import { createSignal, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import { Icon } from "./icon.tsx";

/**
 * One finished run: how long it worked, folded away, then its last message and what it produced.
 * @primitive ResultCard
 */
export function ResultCard(props: {
  worked: string;
  label?: string | undefined;
  foot?: JSX.Element;
  diffstat?: { added: number; deleted: number } | null | undefined;
  run?: JSX.Element;
  expired?: boolean | undefined;
  children?: JSX.Element;
}) {
  const [open, setOpen] = createSignal(false, { name: "result-card-open" });
  const foldable = () => Boolean(props.run) && !props.expired;
  return (
    <section data-component="result-card" class="flex flex-col gap-5" aria-label={`${props.label || props.worked} result`}>
      <button
        type="button"
        data-part="header"
        class="flex h-[38px] w-full cursor-pointer items-center gap-1.5 rounded-sm border-0 border-b border-solid border-border bg-transparent px-0.5 text-left text-title font-normal text-muted transition-colors duration-(--motion-fast) ease-(--ease-out) hover:text-fg focus-visible:shadow-focus focus-visible:outline-none disabled:cursor-default disabled:hover:text-muted"
        aria-expanded={foldable() ? (open() ? "true" : "false") : undefined}
        disabled={!foldable()}
        onClick={() => setOpen((o) => !o)}
      >
        <span>{props.worked}</span>
        <Show when={foldable()}>
          <Icon name="down" class="size-3.5 transition-[rotate] duration-(--motion-base) ease-(--ease-out) in-aria-expanded:rotate-180" />
        </Show>
        <Show when={props.expired}>
          <span class="text-sm text-meta">· transcript expired</span>
        </Show>
        <Show when={props.label}>
          <span data-part="label" class="ml-auto text-sm text-meta">
            {props.label}
          </span>
        </Show>
      </button>
      <Show when={open() && foldable()}>
        <div data-part="run" class="flex flex-col gap-5">
          {props.run}
        </div>
      </Show>
      <Show when={props.children}>
        <div data-part="body" class="max-w-[70ch] text-read leading-read text-pretty text-fg">
          {props.children}
        </div>
      </Show>
      <Show when={props.foot || props.diffstat}>
        <div data-part="foot" class="flex flex-wrap items-center gap-x-3.5 gap-y-1.5 text-sm text-meta tabular-nums">
          <Show when={props.diffstat}>
            {(d) => (
              <span data-part="diffstat" class="font-mono">
                <span class="text-add">+{d().added}</span> <span class="text-del">−{d().deleted}</span>
              </span>
            )}
          </Show>
          {props.foot}
        </div>
      </Show>
    </section>
  );
}
