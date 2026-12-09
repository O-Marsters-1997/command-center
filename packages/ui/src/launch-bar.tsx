import { createMemo, createSignal, For, Show } from "solid-js";
import type { LaunchFeature, Launcher } from "@cc/wire/viewkit.ts";
import { Avatar } from "./avatar.tsx";
import { Icon } from "./icon.tsx";
import { field } from "./input.tsx";
import { Kbd } from "./kbd.tsx";

export type LaunchBarProps = {
  launcher: Launcher;
  onLaunch: (feature: LaunchFeature) => void;
  onTrack: (repo: string) => void;
};

const haystack = (f: LaunchFeature) => `${f.title} ${f.name} ${f.project.name}`.toLowerCase();

/**
 * One quiet line that unfolds into the ready features, or into a repo field when no project is tracked.
 * @primitive LaunchBar
 */
export function LaunchBar(props: LaunchBarProps) {
  const [open, setOpen] = createSignal(false, { name: "launch-bar-open" });
  const [query, setQuery] = createSignal("", { name: "launch-bar-query" });
  const matches = createMemo(
    () => {
      const q = query().trim().toLowerCase();
      return props.launcher.features.filter((f) => !q || haystack(f).includes(q));
    },
    { name: "launch-bar-matches" },
  );
  const listId = "launch-bar-list";
  const noteId = "launch-bar-note";

  const close = () => {
    setOpen(false);
    setQuery("");
  };
  const launch = (feature: LaunchFeature) => {
    close();
    props.onLaunch(feature);
  };
  const submit = () => {
    if (props.launcher.track_repo) {
      const repo = query().trim();
      if (!repo) return;
      close();
      props.onTrack(repo);
      return;
    }
    const top = matches()[0];
    if (top) launch(top);
  };
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === "Escape") {
      e.preventDefault();
      close();
      (e.currentTarget as HTMLElement).blur();
    } else if (e.key === "Enter") {
      e.preventDefault();
      submit();
    } else {
      setOpen(true);
    }
  };

  return (
    <div
      class="relative w-full text-left"
      data-component="launch-bar"
      data-launch-bar={open() ? "open" : "closed"}
      onFocusOut={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) close();
      }}
    >
      <div
        class={field({
          class:
            "flex w-full items-center gap-2 px-2.5 focus-within:border-accent-line focus-within:shadow-[0_0_0_3px_var(--color-accent-soft)]",
        })}
        onClick={() => setOpen(true)}
      >
        <Icon name="plus" class="text-meta" />
        <Show when={props.launcher.project}>
          <span class="inline-flex h-5 shrink-0 items-center gap-1 rounded-xs bg-hover px-1.5 text-xs text-fg-2">
            <Avatar initial={props.launcher.project.charAt(0).toUpperCase()} />
            {props.launcher.project}
          </span>
        </Show>
        <input
          class="min-w-0 flex-1 border-0 bg-transparent py-1.5 text-sm text-fg caret-accent outline-none placeholder:text-muted"
          type="text"
          autocomplete="off"
          data-key="c"
          aria-label={props.launcher.track_repo ? "Repo to track" : "Launch a feature"}
          role={props.launcher.track_repo ? undefined : "combobox"}
          aria-expanded={props.launcher.track_repo ? undefined : open() ? "true" : "false"}
          aria-controls={!props.launcher.track_repo && open() ? listId : undefined}
          aria-autocomplete={props.launcher.track_repo ? undefined : "list"}
          aria-describedby={props.launcher.note ? noteId : undefined}
          placeholder={props.launcher.placeholder}
          value={query()}
          onFocus={() => setOpen(true)}
          onInput={(e) => {
            setQuery(e.currentTarget.value);
            setOpen(true);
          }}
          onKeyDown={onKeyDown}
        />
        <Show when={props.launcher.hint}>
          <span class="shrink-0 text-xs text-muted">{props.launcher.hint}</span>
        </Show>
        <Kbd small aria-hidden="true">
          C
        </Kbd>
      </div>
      <Show when={open() && props.launcher.note}>
        <p id={noteId} class="mt-1.5 mb-0 px-1 text-xs text-muted">
          {props.launcher.note}
        </p>
      </Show>
      <Show when={open() && !props.launcher.track_repo}>
        <ul
          id={listId}
          role="listbox"
          aria-label="Ready features"
          class="absolute inset-x-0 top-full z-10 mt-1 m-0 grid max-h-72 list-none gap-0.5 overflow-auto rounded-lg bg-surface p-1 shadow-raised"
          onMouseDown={(e) => e.preventDefault()}
        >
          <For
            each={matches()}
            keyed={(f) => f.name}
            fallback={<li class="px-2.5 py-2 text-sm text-muted">No ready feature matches.</li>}
          >
            {(f, i) => (
              <li
                role="option"
                aria-selected={i() === 0 ? "true" : "false"}
                class="grid cursor-pointer grid-cols-[auto_1fr] items-center gap-x-2.5 rounded-sm px-2.5 py-1.5 text-sm hover:bg-surface-2 aria-selected:bg-accent-soft"
                onClick={() => launch(f())}
              >
                <Avatar initial={f().project.name.charAt(0).toUpperCase() || "?"} />
                <span class="min-w-0 truncate font-medium text-fg">{f().title}</span>
                <span class="col-start-2 truncate text-xs text-meta">{f().meta}</span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </div>
  );
}
