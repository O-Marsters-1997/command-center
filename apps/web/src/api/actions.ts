import type { LaunchModal, LaunchPreviewView, SettingSaved, SettingWrite } from "@cc/wire/view.ts";
import { createSignal } from "solid-js";
import { verbFailure } from "../lib/failure.ts";
import { get, post, postJson, request } from "./client.ts";

export const postVerb = async (fields: Record<string, string>) => void (await post("/api/verb", fields));

export const postPause = async (path: string) => void (await post(path, {}));

export const saveSetting = (w: SettingWrite) =>
  postJson<SettingSaved>("/api/settings", w.reset ? { key: w.key, reset: "true" } : { key: w.key, value: w.value });

export const postUndo = async (fields: Record<string, string>) => void (await post("/api/verb/undo", fields));

export const postLaunch = async (body: URLSearchParams) => void (await post("/api/launch", body));

export async function launchWithDefaults(feature: string) {
  const modal = await get<LaunchModal>(`/api/launch/candidates?feature=${encodeURIComponent(feature)}`);
  const launchable = modal.candidates.filter((c) => c.label !== "refused");
  if (modal.pending || modal.refused || launchable.length === 0) throw new Error(`${feature} has nothing to launch.`);
  const body = new URLSearchParams([
    ["model", modal.default_model],
    ["effort", ""],
    ["workflow", ""],
  ]);
  for (const c of launchable) {
    body.append("ticket", c.url);
    body.append("hash", `${c.url} ${c.prompt_hash}`);
    body.append("factory", `${c.url} ${c.workflow.name} ${c.workflow.revision}`);
  }
  await postLaunch(body);
}

export const markVisit = async () => void (await request("/api/visit", { method: "POST", body: new URLSearchParams() }));

export const trackRepo = async (repo: string) => void (await post("/api/repos/track", { repo }));

export async function fetchLaunchPreview(picks: readonly string[]): Promise<LaunchPreviewView> {
  const body = new URLSearchParams(picks.map((url) => ["picks", url]));
  const res = await request("/api/launch/preview", { method: "POST", body });
  if (!res.ok) throw new Error(verbFailure(res.status, await res.text()));
  return (await res.json()) as LaunchPreviewView;
}

export function createVerb(fields: () => Record<string, string>, path: string | (() => string) = "/api/verb") {
  const [error, setError] = createSignal<string | undefined>(undefined, { name: "verb-error" });
  const run = async () => {
    setError(undefined);
    try {
      await post(typeof path === "function" ? path() : path, fields());
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };
  return { error, run };
}
