import type { Banner } from "@cc/wire/view.ts";
import { failureText, verbFailure } from "../lib/failure.ts";
import { databaseDown, databaseUp } from "../primitives/connection.ts";
import { invalidate } from "./stream.ts";

export type Fields = FormData | URLSearchParams | Record<string, string>;

export async function request(path: string, init?: RequestInit): Promise<Response> {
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
