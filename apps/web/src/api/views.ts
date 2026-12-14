import { createProjection, type ProjectionOptions } from "solid-js";
import { verbFailure } from "../lib/failure.ts";
import { request } from "./client.ts";
import { streamSeq } from "./stream.ts";

export class ViewError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

const cached = new Map<string, { etag: string; body: object }>();

async function fetchView(path: string): Promise<object> {
  const hit = cached.get(path);
  let res: Response;
  try {
    res = await request(`/api${path}`, hit ? { headers: { "If-None-Match": hit.etag } } : {});
  } catch (err) {
    if (hit) return hit.body;
    throw err;
  }
  if (res.status === 503) {
    if (hit) return hit.body;
    throw new Error(`${path}: 503`);
  }
  if (res.status === 304 && hit) return hit.body;
  if (!res.ok) throw new ViewError(res.status, verbFailure(res.status, await res.text()));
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
