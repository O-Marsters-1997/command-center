import { omit, Show } from "solid-js";
import { Icon } from "./icon.tsx";
import { field, type InputProps } from "./input.tsx";
import { Kbd } from "./kbd.tsx";

export type SearchInputProps = InputProps & {
  /** Draws a search icon and this key hint inside the field. */
  shortcut?: string;
};

/**
 * A search field that never autocompletes; `shortcut` adds an icon and a key hint.
 * @primitive SearchInput
 */
export function SearchInput(props: SearchInputProps) {
  const rest = omit(props, "class", "shortcut");
  const input = () => (
    <input
      autocomplete="off"
      {...rest}
      data-component={props.shortcut ? undefined : "search-input"}
      data-part="input"
      type="search"
      class={field({ class: [props.shortcut && "box-border h-[30px] w-full pr-10 pl-[30px]", props.class] })}
    />
  );
  return (
    <Show when={props.shortcut} fallback={input()}>
      <div data-component="search-input" class="relative">
        {input()}
        <Icon name="search" class="pointer-events-none absolute top-2 left-[9px] text-meta" />
        <Kbd class="absolute top-[6px] right-[7px]" aria-hidden="true">
          {props.shortcut}
        </Kbd>
      </div>
    </Show>
  );
}
