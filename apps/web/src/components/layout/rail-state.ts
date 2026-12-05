import { ago } from "../../lib/elapsed";

export function railPath(current: string): string {
  return `/rail?${new URLSearchParams({ current })}`;
}

export function palettePath(current: string): string {
  return `/palette?${new URLSearchParams({ current })}`;
}

export function stampAgo(stamp: string, at: number): string {
  return stamp === "" ? "never" : ago(at - Date.parse(stamp));
}
