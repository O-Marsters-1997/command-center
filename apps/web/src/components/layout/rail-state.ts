import { ago } from "../../lib/elapsed";
import type { Rail, RailFeature } from "@cc/wire/view.ts";

export const sidebar = { min: 220, max: 440, initial: 264, strip: 56 } as const;

const keyStep = 16;

export function clampWidth(px: number): number {
  if (!Number.isFinite(px)) return sidebar.initial;
  return Math.min(sidebar.max, Math.max(sidebar.min, Math.round(px)));
}

export function keyedWidth(width: number, key: string): number | null {
  if (key === "ArrowLeft") return clampWidth(width - keyStep);
  if (key === "ArrowRight") return clampWidth(width + keyStep);
  return null;
}

export function withOpen(closed: readonly string[], key: string, open: boolean): string[] {
  if (open !== closed.includes(key)) return closed as string[];
  return open ? closed.filter((k) => k !== key) : [...closed, key];
}

export function railPath(current: string, query: string): string {
  const params = new URLSearchParams({ current });
  if (query !== "") params.set("q", query);
  return `/rail?${params}`;
}

export function stampAgo(stamp: string, at: number): string {
  return stamp === "" ? "never" : ago(at - Date.parse(stamp));
}

export function waitingCount(f: Pick<RailFeature, "waiting" | "blocked" | "ready">): number {
  return f.waiting.length + f.blocked + f.ready;
}

export function waitingLine(f: Pick<RailFeature, "blocked" | "ready">): string {
  const parts: string[] = [];
  if (f.blocked > 0) parts.push(`${f.blocked} blocked`);
  if (f.ready > 0) parts.push(`${f.ready} ready`);
  return parts.join(", ");
}

export function noMatch(rail: Pick<Rail, "query" | "needs_you" | "features" | "settled">): boolean {
  return (
    rail.query !== "" &&
    rail.needs_you.length === 0 &&
    rail.features.length === 0 &&
    rail.settled.items.length === 0
  );
}

export function markInitial(name: string): string {
  return (Array.from(name)[0] ?? "").toUpperCase();
}
