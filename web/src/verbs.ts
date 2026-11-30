import { invalidate } from "./stream.ts";

export async function postVerb(fields: Record<string, string>): Promise<void> {
  const res = await fetch("/verb", { method: "POST", body: new URLSearchParams(fields) });
  if (!res.ok) throw new Error(`verb ${fields.verb}: ${res.status}`);
  invalidate();
}

export async function postLaunch(body: URLSearchParams): Promise<void> {
  const res = await fetch("/launch", { method: "POST", body });
  if (!res.ok) throw new Error((await res.text()).trim() || `launch: ${res.status}`);
  invalidate();
}
