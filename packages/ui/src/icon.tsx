import { Match, Switch } from "solid-js";
import { tv } from "./tv";

export const icon = tv({
  base: "flex-none fill-none stroke-current [stroke-linecap:round] [stroke-linejoin:round] [stroke-width:1.2] [:where(&)]:size-4",
});

export const iconNames = [
  "chev",
  "down",
  "back",
  "x",
  "search",
  "panel",
  "plus",
  "more",
  "diff",
  "send",
  "pr",
  "factory",
  "ticket",
  "chart",
  "repo",
  "home",
  "activity",
  "keys",
  "launch",
  "pause",
  "board",
  "graph",
  "waves",
  "right",
  "check",
  "log",
  "settings",
  "arrow",
  "shield",
  "wrench",
  "terminal",
  "pencil",
  "file",
  "checks",
  "details",
  "changes",
  "folder",
  "branch",
  "mic",
  "machine",
  "agent",
  "gauge",
  "user",
] as const;

export type IconName = (typeof iconNames)[number];

/**
 * A decorative line icon, hidden from assistive technology.
 * @primitive Icon
 */
export function Icon(props: { name: IconName; class?: string }) {
  return (
    <svg data-component="icon" class={icon({ class: props.class })} viewBox="0 0 16 16" aria-hidden="true">
      <Switch>
        <Match when={props.name === "chev"}>
          <path d="M6 4l4 4-4 4" />
        </Match>
        <Match when={props.name === "down"}>
          <path d="M4.5 6.5L8 10l3.5-3.5" />
        </Match>
        <Match when={props.name === "back"}>
          <path d="M10 3.5L5.5 8 10 12.5" />
        </Match>
        <Match when={props.name === "x"}>
          <path d="M4.5 4.5l7 7M11.5 4.5l-7 7" />
        </Match>
        <Match when={props.name === "search"}>
          <circle cx="7" cy="7" r="4" />
          <path d="M10 10l3 3" />
        </Match>
        <Match when={props.name === "panel"}>
          <rect x="2.5" y="3" width="11" height="10" rx="1.5" />
          <path d="M9.5 3v10" />
        </Match>
        <Match when={props.name === "plus"}>
          <path d="M8 3.5v9M3.5 8h9" />
        </Match>
        <Match when={props.name === "more"}>
          <circle cx="3.5" cy="8" r=".9" />
          <circle cx="8" cy="8" r=".9" />
          <circle cx="12.5" cy="8" r=".9" />
        </Match>
        <Match when={props.name === "diff"}>
          <path d="M5 2.5v6M2 5.5h6M8.5 11h5" />
        </Match>
        <Match when={props.name === "send"}>
          <path d="M8 13V3.5M4 7.5l4-4 4 4" />
        </Match>
        <Match when={props.name === "pr"}>
          <circle cx="4.5" cy="4" r="1.5" />
          <circle cx="4.5" cy="12" r="1.5" />
          <circle cx="11.5" cy="12" r="1.5" />
          <path d="M4.5 5.5v5M11.5 10.5V7a2 2 0 00-2-2H7.5" />
          <path d="M9 3.5L7.5 5 9 6.5" />
        </Match>
        <Match when={props.name === "factory"}>
          <path d="M2.5 13.5v-6l3.5 2v-2l3.5 2V3.5h4v10z" />
          <path d="M2 13.5h12" />
        </Match>
        <Match when={props.name === "ticket"}>
          <path d="M2.5 5a1 1 0 011-1h9a1 1 0 011 1v1.5a1.5 1.5 0 000 3V11a1 1 0 01-1 1h-9a1 1 0 01-1-1V9.5a1.5 1.5 0 000-3z" />
          <path d="M10 4v8" stroke-dasharray="1.5 1.5" />
        </Match>
        <Match when={props.name === "chart"}>
          <path d="M2.5 13.5h11" />
          <path d="M4.5 11V8M8 11V4.5M11.5 11V6.5" />
        </Match>
        <Match when={props.name === "repo"}>
          <path d="M4 2.5h8.5v9H4.5a1.5 1.5 0 000 3h8" />
          <path d="M3 4v9" />
        </Match>
        <Match when={props.name === "home"}>
          <path d="M2.5 7.5L8 3l5.5 4.5" />
          <path d="M4 6.5v6.5h8V6.5" />
        </Match>
        <Match when={props.name === "activity"}>
          <path d="M2 8h2.5l2-4.5 3 9 2-4.5H14" />
        </Match>
        <Match when={props.name === "keys"}>
          <rect x="1.5" y="4" width="13" height="8" rx="1.5" />
          <path d="M4 7h1M7 7h2M11 7h1M5 9.5h6" />
        </Match>
        <Match when={props.name === "launch"}>
          <path d="M8 13.5V6M4.5 9.5L8 6l3.5 3.5" />
          <path d="M3 3h10" />
        </Match>
        <Match when={props.name === "log"}>
          <path d="M3 4h10M3 8h10M3 12h6" />
        </Match>
        <Match when={props.name === "settings"}>
          <path d="M2.5 4.5h6M11.5 4.5h2M2.5 11.5h2M7.5 11.5h6" />
          <circle cx="10" cy="4.5" r="1.5" />
          <circle cx="6" cy="11.5" r="1.5" />
        </Match>
        <Match when={props.name === "pause"}>
          <path d="M6 4v8M10 4v8" />
        </Match>
        <Match when={props.name === "board"}>
          <rect x="2.5" y="3" width="3" height="10" rx="1" />
          <rect x="6.5" y="3" width="3" height="7" rx="1" />
          <rect x="10.5" y="3" width="3" height="5" rx="1" />
        </Match>
        <Match when={props.name === "graph"}>
          <circle cx="4" cy="4" r="1.5" />
          <circle cx="4" cy="12" r="1.5" />
          <circle cx="12" cy="8" r="1.5" />
          <path d="M5.5 4.5l5 3M5.5 11.5l5-3" />
        </Match>
        <Match when={props.name === "waves"}>
          <path d="M2.5 5h5M2.5 8h8M2.5 11h11" />
        </Match>
        <Match when={props.name === "right"}>
          <path d="M3 8h10M9 4l4 4-4 4" />
        </Match>
        <Match when={props.name === "check"}>
          <path d="M3.5 8.5l3 3 6-7" />
        </Match>
        <Match when={props.name === "arrow"}>
          <path d="M4 12L12 4M6 4h6v6" />
        </Match>
        <Match when={props.name === "shield"}>
          <path d="M8 2.5l4.5 1.5v3.5c0 3-2 5-4.5 6-2.5-1-4.5-3-4.5-6V4z" />
        </Match>
        <Match when={props.name === "wrench"}>
          <path d="M10.6 3.7a3 3 0 00-3.7 3.9l-3.5 3.5a1.2 1.2 0 001.7 1.7l3.5-3.5a3 3 0 003.9-3.7l-1.6 1.6-1.3-.3-.3-1.3z" />
        </Match>
        <Match when={props.name === "terminal"}>
          <rect x="2" y="3" width="12" height="10" rx="1.5" />
          <path d="M4.5 6.5L6.5 8l-2 1.5M8 10h3" />
        </Match>
        <Match when={props.name === "pencil"}>
          <path d="M10.5 3l2.5 2.5-7 7H3.5V10z" />
          <path d="M9 4.5L11.5 7" />
        </Match>
        <Match when={props.name === "file"}>
          <path d="M4 2.5h5l3 3v8H4z" />
          <path d="M9 2.5v3h3" />
        </Match>
        <Match when={props.name === "checks"}>
          <path d="M2.5 4.5l1.5 1.5 2.5-3M2.5 11l1.5 1.5 2.5-3M8.5 4.5h5M8.5 11h5" />
        </Match>
        <Match when={props.name === "details"}>
          <rect x="2.5" y="2.5" width="11" height="11" rx="2" />
          <path d="M5.5 6h5M5.5 8.5h5M5.5 11h3" />
        </Match>
        <Match when={props.name === "changes"}>
          <circle cx="4.5" cy="4" r="1.5" />
          <circle cx="11.5" cy="12" r="1.5" />
          <path d="M4.5 5.5v3a2 2 0 002 2h3.5M11.5 10.5v-3a2 2 0 00-2-2H6" />
        </Match>
        <Match when={props.name === "folder"}>
          <path d="M2.5 4.5a1 1 0 011-1h3l1.5 1.5h4.5a1 1 0 011 1v6a1 1 0 01-1 1h-9a1 1 0 01-1-1z" />
        </Match>
        <Match when={props.name === "branch"}>
          <circle cx="5" cy="4" r="1.5" />
          <circle cx="5" cy="12" r="1.5" />
          <circle cx="11" cy="6" r="1.5" />
          <path d="M5 5.5v5M11 7.5c0 2-2 2.5-6 3" />
        </Match>
        <Match when={props.name === "mic"}>
          <rect x="6" y="2" width="4" height="7" rx="2" />
          <path d="M3.5 7.5a4.5 4.5 0 009 0M8 12v2" />
        </Match>
        <Match when={props.name === "machine"}>
          <rect x="2" y="3" width="12" height="7.5" rx="1.5" />
          <path d="M5.5 13.5h5M8 10.5v3" />
        </Match>
        <Match when={props.name === "agent"}>
          <rect x="3" y="5" width="10" height="8" rx="2" />
          <path d="M8 5V2.5M6 9h.01M10 9h.01" />
        </Match>
        <Match when={props.name === "gauge"}>
          <path d="M2.5 11a5.5 5.5 0 0111 0" />
          <path d="M8 11l2.5-3" />
        </Match>
        <Match when={props.name === "user"}>
          <circle cx="8" cy="6" r="2.5" />
          <path d="M3 13.5a5 5 0 0110 0" />
        </Match>
      </Switch>
    </svg>
  );
}
