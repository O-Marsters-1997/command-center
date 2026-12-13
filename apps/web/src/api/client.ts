import type { Banner } from "@cc/wire/view.ts";
import { failureText, verbFailure } from "../lib/failure.ts";
import { databaseDown, databaseUp } from "../primitives/connection.ts";
import { invalidate } from "./stream.ts";

export type Fields = FormData | URLSearchParams | Record<string, string>;

const previewKey = "cc-preview-data";

export const previewSources = ["live", "capture", "prototype"] as const;
export type PreviewSource = (typeof previewSources)[number];

const fromParam: Record<string, PreviewSource> = { "0": "live", "1": "capture", prototype: "prototype" };
const requested = import.meta.env.DEV ? fromParam[new URLSearchParams(location.search).get("preview") ?? ""] : undefined;
if (requested === "live") localStorage.removeItem(previewKey);
else if (requested) localStorage.setItem(previewKey, requested === "capture" ? "1" : requested);

export function previewSource(): PreviewSource {
  if (!import.meta.env.DEV) return "live";
  const stored = localStorage.getItem(previewKey);
  return stored === "1" ? "capture" : stored === "prototype" ? "prototype" : "live";
}

export const previewing = () => previewSource() !== "live";

export function choosePreview(source: PreviewSource) {
  if (source === "live") localStorage.removeItem(previewKey);
  else localStorage.setItem(previewKey, source === "capture" ? "1" : source);
  location.reload();
}

export async function request(path: string, init?: RequestInit): Promise<Response> {
  if (import.meta.env.DEV && previewSource() === "capture")
    return (await import("./preview/fixtures.ts")).previewResponse(path, init);
  if (import.meta.env.DEV && previewSource() === "prototype")
    return (await import("./preview/prototype.ts")).prototypeResponse(path, init);
  const res = await fetch(path, init);
  if (res.status === 503) {
    const banner = (await res
      .clone()
      .json()
      .catch(() => undefined)) as Banner | undefined;
    databaseDown(banner?.text || failureText("responseError", 503));
  } else {
    databaseUp();
  }
  return res;
}

export async function get<T>(path: string): Promise<T> {
  const res = await request(path);
  if (!res.ok) throw new Error(verbFailure(res.status, await res.text()));
  return (await res.json()) as T;
}

export async function post(path: string, fields: Fields): Promise<Response> {
  const body =
    fields instanceof FormData
      ? new URLSearchParams([...fields.entries()].filter((e): e is [string, string] => typeof e[1] === "string"))
      : new URLSearchParams(fields);
  let res: Response;
  try {
    res = await request(path, { method: "POST", body, redirect: "manual" });
  } catch {
    throw new Error(failureText("sendError"));
  }
  if (!res.ok && res.type !== "opaqueredirect") throw new Error(verbFailure(res.status, await res.text()));
  invalidate();
  return res;
}

export async function postJson<T = undefined>(path: string, fields: Fields): Promise<T> {
  const res = await post(path, fields);
  return (res.status === 204 ? undefined : await res.json()) as T;
}
