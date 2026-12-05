import type { LaunchPreviewView } from "@cc/wire/view.ts";
import { createSignal } from "solid-js";
import { verbFailure } from "../lib/failure.ts";
import { post, request } from "./client.ts";

export const postVerb = async (fields: Record<string, string>) => void (await post("/api/verb", fields));

export const postPause = async (path: string) => void (await post(path, {}));

export const postUndo = async (fields: Record<string, string>) => void (await post("/api/verb/undo", fields));

export const postLaunch = async (body: URLSearchParams) => void (await post("/api/launch", body));

export async function fetchLaunchPreview(picks: readonly string[]): Promise<LaunchPreviewView> {
  const body = new URLSearchParams(picks.map((url) => ["picks", url]));
  const res = await request("/api/launch/preview", { method: "POST", body });
  if (!res.ok) throw new Error(verbFailure(res.status, await res.text()));
  return (await res.json()) as LaunchPreviewView;
}

export function createVerb(fields: () => Record<string, string>, path = "/api/verb") {
  const [error, setError] = createSignal<string | undefined>(undefined, { name: "verb-error" });
  const run = async () => {
    setError(undefined);
    try {
      await post(path, fields());
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };
  return { error, run };
}
