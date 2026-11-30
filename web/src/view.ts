import { createProjection, type ProjectionOptions } from "solid-js";
import { streamSeq } from "./stream.ts";

const cached = new Map<string, { etag: string; body: object }>();

async function fetchView(path: string): Promise<object> {
  const hit = cached.get(path);
  const res = await fetch(`/api${path}`, hit ? { headers: { "If-None-Match": hit.etag } } : {});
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
