import { createSignal, Show } from "solid-js";
import type { JSX } from "@solidjs/web";
import type { GlyphWord } from "@cc/wire/plan.ts";
import { Icon } from "./icon.tsx";
import { StatusDot } from "./status-dot.tsx";

/**
 * What one finished run did: its outcome, its last message, its links, and the run itself folded away.
 * @primitive ResultCard
 */
export function ResultCard(props: {
  label: string;
  glyph?: GlyphWord | undefined;
  word?: string | undefined;
  meta?: string | undefined;
  foot?: JSX.Element;
  diffstat?: { added: number; deleted: number } | null | undefined;
  run?: JSX.Element;
  runNoun?: string;
  expired?: boolean | undefined;
  children?: JSX.Element;
}) {
  const [open, setOpen] = createSignal(false, { name: "result-card-open" });
  return (
    <section data-component="result-card" class="flex flex-col gap-2.5 rounded-lg bg-raised px-4 py-3.5 shadow-raised" aria-label={`${props.label} result`}>
      <div data-part="header" class="flex items-center gap-2.5">
        <span class="font-semibold">{props.label}</span>
        <Show when={props.glyph}>
          {(glyph) => (
            <span class="flex text-sm">
              <StatusDot word={glyph()}>{props.word}</StatusDot>
            </span>
          )}
        </Show>
        <Show when={props.meta}>
          <span class="ml-auto text-sm text-meta tabular-nums max-phone:hidden">{props.meta}</span>
        </Show>
      </div>
      <Show when={props.children}>
        <div data-part="body" class="text-md leading-[1.6] text-pretty text-fg-2">{props.children}</div>
      </Show>
      <Show when={props.foot || props.diffstat || props.run || props.expired}>
        <div data-part="foot" class="flex items-center gap-3 border-t border-border-soft pt-2.5">
          <Show when={props.diffstat}>
            {(d) => (
              <span data-part="diffstat" class="font-mono text-sm tabular-nums">
                <span class="text-add">+{d().added}</span> <span class="text-del">−{d().deleted}</span>
              </span>
            )}
          </Show>
          {props.foot}
          <Show when={props.expired}>
            <span class="ml-auto text-sm text-meta">Transcript expired: the log is no longer kept</span>
          </Show>
          <Show when={props.run && !props.expired}>
            <button
              type="button"
              class="ml-auto inline-flex h-[26px] cursor-pointer items-center gap-1 rounded-sm border-0 bg-transparent pr-1 pl-2 text-sm text-muted transition-[background-color,color] duration-(--motion-fast) ease-(--ease-out) hover:bg-hover hover:text-fg focus-visible:shadow-focus focus-visible:outline-none"
              aria-expanded={open() ? "true" : "false"}
              onClick={() => {
                setOpen((o) => !o);
              }}
            >
              <span>{open() ? "Hide" : "Show"} {props.runNoun ?? "run"}</span>
              <Icon
                name="chev"
                class="size-3.5 text-meta transition-[rotate] duration-(--motion-base) ease-(--ease-out) in-aria-expanded:rotate-90"
              />
            </button>
          </Show>
        </div>
      </Show>
      <Show when={open() && props.run && !props.expired}>
        <div class="-mt-2.5 flex flex-col gap-[18px] pt-3.5 pb-1">{props.run}</div>
      </Show>
    </section>
  );
}
