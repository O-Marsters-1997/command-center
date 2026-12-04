import { For } from "solid-js";
import { Avatar } from "@cc/ui/avatar.tsx";

/** A radio group of hue avatars for choosing a hue slot. */
export function Swatches(props: { hues: number[]; checked: number }) {
  return (
    <fieldset class="flex flex-wrap items-center gap-2">
      <legend class="sr-only">hue</legend>
      <For each={props.hues}>
        {(hue) => (
          <label class="cursor-pointer rounded-full has-[:checked]:ring-2 has-[:checked]:ring-accent has-[:focus-visible]:ring-2">
            <input
              type="radio"
              name="hue"
              value={String(hue)}
              class="sr-only"
              aria-label={`hue ${hue}`}
              checked={hue === props.checked}
            />
            <Avatar initial={String(hue)} />
          </label>
        )}
      </For>
    </fieldset>
  );
}
