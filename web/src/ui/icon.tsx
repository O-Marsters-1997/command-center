<<<<<<< HEAD
const paths = {
  chev: "m9 6 6 6-6 6",
  x: "M6 6l12 12M18 6 6 18",
};

export function Icon(props: { name: keyof typeof paths }) {
  return (
    <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
      <path d={paths[props.name]} />
=======
import { Match, Switch } from "solid-js";

export type IconName = "chev" | "broom" | "search" | "panel" | "term";

export function Icon(props: { name: IconName }) {
  return (
    <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
      <Switch>
        <Match when={props.name === "chev"}>
          <path d="m9 6 6 6-6 6" />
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
>>>>>>> origin/issue-1269/rail
    </svg>
  );
}
