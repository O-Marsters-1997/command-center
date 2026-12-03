import { invalidate } from "./stream.ts";

export async function postForm<T = undefined>(path: string, body: FormData | URLSearchParams): Promise<T> {
  const fields =
    body instanceof FormData
      ? new URLSearchParams([...body.entries()].filter((e): e is [string, string] => typeof e[1] === "string"))
      : body;
  const res = await fetch(`/api${path}`, { method: "POST", body: fields });
  if (!res.ok) throw new Error((await res.text()).trim() || `${path}: ${res.status}`);
  invalidate();
  return (res.status === 204 ? undefined : await res.json()) as T;
}
