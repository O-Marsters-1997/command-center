import { createSignal } from "solid-js";
import { post } from "./client.ts";

export const postVerb = async (fields: Record<string, string>) => void (await post("/api/verb", fields));

export const postUndo = async (fields: Record<string, string>) => void (await post("/api/verb/undo", fields));

export const postLaunch = async (body: URLSearchParams) => void (await post("/api/launch", body));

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
