import { For, onSettled, Show } from "solid-js";
import type { EmptyState, LaunchFeature } from "@cc/wire/viewkit.ts";
import { button } from "./button.tsx";
import { Icon } from "./icon.tsx";
import { Kbd } from "./kbd.tsx";
import { LaunchBar } from "./launch-bar.tsx";
import { StatusDot } from "./status-dot.tsx";

export type ConsoleProps = {
  state: EmptyState;
  onLaunch: (feature: LaunchFeature) => void;
  onTrack: (repo: string) => void;
  class?: string;
};

function Mark(props: { kind: EmptyState["kind"] }) {
  return (
    <span
      class="mb-4 grid size-11 place-items-center rounded-lg bg-raised text-muted shadow-[0_0_0_1px_var(--color-border)]"
      aria-hidden="true"
      data-mark={props.kind}
    >
      {props.kind === "caught-up" ? (
        <StatusDot word="done" />
      ) : props.kind === "filtered" ? (
        <Icon name="search" />
      ) : (
        <span class="size-5 rounded-xs bg-fg shadow-[inset_0_0_0_4px_var(--color-raised)]" />
      )}
    </span>
  );
}

/**
 * The page-level message for a route with nothing to list, built by the server.
 * @primitive Console
 */
export function Console(props: ConsoleProps) {
  let clear: HTMLAnchorElement | undefined;
  onSettled(() => {
    if (!props.state.clear) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !e.defaultPrevented) clear?.click();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  });
  return (
    <section
      class={[
        "mx-auto flex w-full flex-col items-center text-center",
        props.state.compact ? "max-w-[560px] pb-6 pt-4" : "max-w-[440px] pt-[clamp(24px,6vh,64px)]",
        props.class,
      ]}
      data-component="console"
      data-console={props.state.kind}
      aria-labelledby="console-title"
    >
      <Mark kind={props.state.kind} />
      <h2 id="console-title" class="m-0 text-lg font-semibold text-fg">
        {props.state.title}
      </h2>
      <p class="mt-1.5 max-w-[46ch] text-muted">{props.state.body}</p>
      <Show when={props.state.launcher}>
        {(launcher) => (
          <div class="mt-5 w-full">
            <LaunchBar launcher={launcher()} onLaunch={props.onLaunch} onTrack={props.onTrack} />
          </div>
        )}
      </Show>
      <Show when={props.state.chips.length > 0}>
        <ul class="mt-3 flex list-none flex-wrap justify-center gap-1.5 p-0" aria-label="active filters">
          <For each={props.state.chips}>
            {(chip) => (
              <li>
                <a
                  class="inline-flex h-6 items-center gap-1 rounded-full bg-hover px-2.5 text-sm text-fg-2 no-underline hover:bg-selected"
                  href={chip.path}
                  aria-label={`Remove ${chip.label}`}
                >
                  {chip.label}
                  <Icon name="x" class="size-3 text-meta" />
                </a>
              </li>
            )}
          </For>
        </ul>
      </Show>
      <Show when={props.state.actions.length > 0}>
        <div class="mt-5 flex flex-wrap justify-center gap-2">
          <For each={props.state.actions}>
            {(action) => (
              <a
                ref={(el) => {
                  if (action.path === props.state.clear) clear = el;
                }}
                class={button({ variant: action.primary ? "primary" : "default" })}
                href={action.path}
              >
                {action.label}
                <Show when={action.key}>
                  <Kbd small aria-hidden="true">
                    {action.key}
                  </Kbd>
                </Show>
              </a>
            )}
          </For>
        </div>
      </Show>
      <Show when={props.state.keys.length > 0}>
        <dl
          class={
            props.state.compact
              ? "mt-4 flex flex-wrap justify-center gap-x-5 gap-y-1"
              : "mt-7 grid w-[min(300px,100%)] gap-0.5 border-t border-border-soft pt-4"
          }
        >
          <For each={props.state.keys}>
            {(hint) => (
              <div class={props.state.compact ? "flex items-center gap-2" : "grid min-h-7 grid-cols-[1fr_auto] items-center"}>
                <dt class="text-left text-muted">{hint.label}</dt>
                <dd class="m-0 flex gap-1">
                  <For each={hint.keys}>{(k) => <Kbd>{k}</Kbd>}</For>
                </dd>
              </div>
            )}
          </For>
        </dl>
      </Show>
    </section>
  );
}
