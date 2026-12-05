import { Match, Switch } from "solid-js";
import { tv } from "tailwind-variants";

export const icon = tv({
  base: "flex-none fill-none stroke-current [stroke-linecap:round] [stroke-linejoin:round] [stroke-width:1.5] [:where(&)]:size-4",
});

export type IconName =
  | "chev"
  | "x"
  | "broom"
  | "search"
  | "panel"
  | "term"
  | "plus"
  | "zap"
  | "inbox"
  | "chart"
  | "repo"
  | "home"
  | "activity"
  | "keys";

/** A decorative line icon, hidden from assistive technology. */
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
        <Match when={props.name === "plus"}>
          <path d="M12 5v14M5 12h14" />
        </Match>
        <Match when={props.name === "zap"}>
          <path d="M13 2 4 14h7l-1 8 9-12h-7l1-8Z" />
        </Match>
        <Match when={props.name === "inbox"}>
          <path d="M3 13h5l1.5 3h5L16 13h5" />
          <path d="M5 5h14l2 8v6H3v-6l2-8Z" />
        </Match>
        <Match when={props.name === "chart"}>
          <path d="M3 3v18h18" />
          <path d="M8 16v-4M13 16V8M18 16v-6" />
        </Match>
        <Match when={props.name === "repo"}>
          <path d="M4 5a2 2 0 0 1 2-2h12v16H6a2 2 0 0 0-2 2V5Z" />
          <path d="M4 19a2 2 0 0 1 2-2h12" />
        </Match>
        <Match when={props.name === "home"}>
          <path d="m3 11 9-8 9 8" />
          <path d="M5 10v10h5v-6h4v6h5V10" />
        </Match>
        <Match when={props.name === "activity"}>
          <path d="M3 12h4l3-8 4 16 3-8h4" />
        </Match>
        <Match when={props.name === "keys"}>
          <rect x="3" y="6" width="18" height="12" rx="2" />
          <path d="M7 10h.01M11 10h.01M15 10h.01M8 14h8" />
        </Match>
      </Switch>
    </svg>
  );
}
