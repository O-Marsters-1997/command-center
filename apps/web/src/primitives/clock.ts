import { createRoot, createSignal } from "solid-js";

const [now, setNow] = createRoot(() => createSignal(Date.now()));
export { now };

export function startClock(ms = 15_000) {
  const id = setInterval(() => setNow(Date.now()), ms);
  return () => clearInterval(id);
}

export function shortAge(stamp: string | number | Date, at: number = now()): string {
  const seconds = Math.floor((at - new Date(stamp).getTime()) / 1000);
  if (seconds < 60) return "now";
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`;
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h`;
  return `${Math.floor(seconds / 86400)}d`;
}
