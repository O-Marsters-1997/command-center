import { invalidate } from "./stream.ts";

export async function postVerb(fields: Record<string, string>): Promise<void> {
  const res = await fetch("/verb", { method: "POST", body: new URLSearchParams(fields) });
  if (!res.ok) throw new Error(`verb ${fields.verb}: ${res.status}`);
  invalidate();
}

export async function postUndo(fields: Record<string, string>): Promise<void> {
  await fetch("/verb/undo", { method: "POST", body: new URLSearchParams(fields) });
  invalidate();
}
