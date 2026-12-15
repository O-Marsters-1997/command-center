import { createHash } from "node:crypto";

export type SyncPlan =
  | { kind: "noop" }
  | { kind: "ship" }
  | { kind: "adopt" }
  | { kind: "conflict"; diff: string };

export const hashTokens = (css: string): string =>
  createHash("sha256").update(css).digest("hex");

const lineDiff = (app: string, proto: string): string => {
  const a = app.split("\n");
  const p = proto.split("\n");
  const out: string[] = [];
  for (let i = 0; i < Math.max(a.length, p.length); i++) {
    if (a[i] === p[i]) continue;
    if (a[i] !== undefined) out.push(`- ${i + 1}: ${a[i]}`);
    if (p[i] !== undefined) out.push(`+ ${i + 1}: ${p[i]}`);
  }
  return out.join("\n");
};

export const planSync = (
  app: string,
  proto: string | null,
  synced: string | null,
): SyncPlan => {
  const appHash = hashTokens(app);
  if (proto === null) return { kind: "ship" };
  if (proto === app) return { kind: "noop" };
  const conflict = { kind: "conflict", diff: lineDiff(app, proto) } as const;
  if (synced === null) return conflict;
  if (hashTokens(proto) === synced) return { kind: "ship" };
  if (appHash === synced) return { kind: "adopt" };
  return conflict;
};
