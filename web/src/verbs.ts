import { invalidate } from "./stream.ts";

async function post(path: string, fields: Record<string, string>): Promise<void> {
  const res = await fetch(path, { method: "POST", body: new URLSearchParams(fields) });
  if (!res.ok) throw new Error(`${path} ${fields.verb ?? fields.ticket}: ${res.status}`);
  invalidate();
}

export const postVerb = (fields: Record<string, string>) => post("/verb", fields);

export const postLaunch = (ticket: string) => post("/launch", { ticket });
