import { createRoot, createSignal } from "solid-js";
import { connectionNotice } from "../lib/failure.ts";
import { now, shortAge } from "./clock.ts";

export const reconnectDelayMs = 3000;

const [online, setOnline] = createRoot(() => createSignal(true));
const [streamDown, setStreamDown] = createRoot(() => createSignal(false));
const [databaseText, setDatabaseText] = createRoot(() => createSignal<string>());
const [lastUpdate, setLastUpdate] = createRoot(() => createSignal(Date.now()));

let downTimer: ReturnType<typeof setTimeout> | undefined;

export function streamLost() {
  downTimer ??= setTimeout(() => setStreamDown(true), reconnectDelayMs);
}

export function streamAlive() {
  clearTimeout(downTimer);
  downTimer = undefined;
  setStreamDown(false);
  setLastUpdate(Date.now());
}

export function databaseDown(text: string) {
  setDatabaseText(text);
}

export function databaseUp() {
  setDatabaseText(undefined);
}

export function watchOnline() {
  const sync = () => setOnline(navigator.onLine);
  sync();
  window.addEventListener("online", sync);
  window.addEventListener("offline", sync);
  return () => {
    window.removeEventListener("online", sync);
    window.removeEventListener("offline", sync);
  };
}

export const notice = () => {
  const text = databaseText();
  return connectionNotice(
    { online: online(), streamDown: streamDown(), databaseDown: text !== undefined },
    shortAge(lastUpdate(), now()),
    text ?? "",
  );
};
