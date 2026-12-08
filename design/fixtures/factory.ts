import type { Prototype } from "./prototype.ts";

export function factoryViews(p: Prototype): Record<string, unknown> {
  void p;
  return {};
}
