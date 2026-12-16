import { readFileSync } from "node:fs";
import vm from "node:vm";

const root = new URL("../prototype/", import.meta.url);
const files = [
  "shell-data.js",
  "data.js",
  "data/home.js",
  "data/tickets.js",
  "data/factory.js",
  "data/feature.js",
  "data/activity.js",
  "data/insights.js",
  "data/projects.js",
  "data/orca.js",
  "data/settings.js",
];

type Loose = Record<string, any>;

export type Prototype = { SHELL: Loose; FIXTURE: Loose; VIEW: Record<string, Loose>; ORCA: Loose };

export function loadPrototype(only: string[] = files): Prototype {
  const window: Loose = {};
  const context = vm.createContext({ window });
  for (const file of only) vm.runInContext(readFileSync(new URL(file, root), "utf8"), context, { filename: file });
  return window as Prototype;
}

export const scope = "command-center";

export function scoped<T>(value: T | Record<string, T>): T {
  return value !== null && typeof value === "object" && scope in value ? (value as Record<string, T>)[scope]! : (value as T);
}
