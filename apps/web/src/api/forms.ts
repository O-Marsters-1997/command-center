import { invalidate } from "./stream.ts";

export async function postForm(path: string, fields: FormData | Record<string, string>): Promise<void> {
  const body = new URLSearchParams(
    fields instanceof FormData ? (fields as unknown as Record<string, string>) : fields,
  );
  const res = await fetch(path, { method: "POST", body, redirect: "manual" });
  if (!res.ok && res.type !== "opaqueredirect") throw new Error(`${path}: ${res.status}`);
  invalidate();
}
