import { Match, Switch } from "solid-js";
import { tv } from "tailwind-variants";

export const icon = tv({
  base: "flex-none fill-none stroke-current [stroke-linecap:round] [stroke-linejoin:round] [stroke-width:1.5] [:where(&)]:size-4",
});

export type IconName = "chev" | "x" | "broom" | "search" | "panel" | "term";

/** A decorative 24px line icon, hidden from assistive technology. */
export function Icon(props: { name: IconName; class?: string }) {
  return (
    <svg class={icon({ class: props.class })} viewBox="0 0 24 24" aria-hidden="true">
      <Switch>
        <Match when={props.name === "chev"}>
          <path d="m9 6 6 6-6 6" />
        </Match>
        <Match when={props.name === "x"}>
          <path d="M6 6l12 12M18 6 6 18" />
        </Match>
        <Match when={props.name === "broom"}>
          <path d="M19 3 11 11" />
          <path d="M8.5 10.5 13.5 15.5" />
          <path d="M8.5 10.5c-2 0-4 1.5-5 4.5L9 21c3-1 4.5-3 4.5-5" />
        </Match>
        <Match when={props.name === "search"}>
          <circle cx="11" cy="11" r="7" />
          <path d="m20 20-3.5-3.5" />
        </Match>
        <Match when={props.name === "panel"}>
          <rect x="3" y="4" width="18" height="16" rx="2" />
          <path d="M9 4v16" />
        </Match>
        <Match when={props.name === "term"}>
          <path d="m5 17 5-5-5-5" />
          <path d="M12 19h7" />
        </Match>
      </Switch>
    </svg>
  );
}
