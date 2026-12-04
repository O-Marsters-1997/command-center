import { createProjection, type ProjectionOptions } from "solid-js";
import { databaseDown, databaseUp } from "../primitives/connection.ts";
import { failureText } from "../lib/failure.ts";
import { streamSeq } from "./stream.ts";
import type { Banner } from "@cc/wire/view.ts";

const cached = new Map<string, { etag: string; body: object }>();

async function fetchView(path: string): Promise<object> {
  const hit = cached.get(path);
  let res: Response;
  try {
    res = await fetch(`/api${path}`, hit ? { headers: { "If-None-Match": hit.etag } } : {});
  } catch (err) {
    if (hit) return hit.body;
    throw err;
  }
  if (res.status === 503) {
    const banner = (await res.json().catch(() => undefined)) as Banner | undefined;
    databaseDown(banner?.text || failureText("responseError", 503));
    if (hit) return hit.body;
    throw new Error(`${path}: 503`);
  }
  databaseUp();
  if (res.status === 304 && hit) return hit.body;
  if (!res.ok) throw new Error(`${path}: ${res.status}`);
  const body = (await res.json()) as object;
  const etag = res.headers.get("ETag");
  if (etag) cached.set(path, { etag, body });
  return body;
}

export function useView<T extends object>(path: () => string, rowKey: NonNullable<ProjectionOptions["key"]>) {
  return createProjection<T>(
    (_draft: T) => {
      streamSeq();
      return fetchView(path()) as Promise<T>;
    },
    {} as never,
    { key: rowKey },
  );
}
