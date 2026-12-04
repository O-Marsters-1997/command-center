import { createSignal } from "solid-js";
import { failureText, verbFailure } from "../lib/failure.ts";
import { invalidate } from "./stream.ts";

async function post(path: string, fields: Record<string, string>): Promise<void> {
  let res: Response;
  try {
    res = await fetch(path, { method: "POST", body: new URLSearchParams(fields) });
  } catch {
    throw new Error(failureText("sendError"));
  }
  if (!res.ok) throw new Error(verbFailure(res.status, await res.text()));
  invalidate();
}

export const postVerb = (fields: Record<string, string>) => post("/api/verb", fields);

export async function postUndo(fields: Record<string, string>): Promise<void> {
  await fetch("/api/verb/undo", { method: "POST", body: new URLSearchParams(fields) });
  invalidate();
}

export async function postLaunch(body: URLSearchParams): Promise<void> {
  const res = await fetch("/api/launch", { method: "POST", body });
  if (!res.ok) throw new Error((await res.text()).trim() || `launch: ${res.status}`);
  invalidate();
}

export function createVerb(fields: () => Record<string, string>) {
  const [error, setError] = createSignal<string>();
  const run = async () => {
    setError(undefined);
    try {
      await postVerb(fields());
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };
  return { error, run };
}
