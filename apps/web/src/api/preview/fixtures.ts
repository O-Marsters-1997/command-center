import capture from "./fixtures.json";

const stamp = /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:\d\d)$/;
const shift = Date.now() - Date.parse(capture.captured_at);

function rebase(value: unknown): unknown {
  if (typeof value === "string" && stamp.test(value) && Date.parse(value) > 0) {
    return new Date(Date.parse(value) + shift).toISOString();
  }
  if (Array.isArray(value)) return value.map(rebase);
  if (value && typeof value === "object") return Object.fromEntries(Object.entries(value).map(([k, v]) => [k, rebase(v)]));
  return value;
}

const views = capture.views as Record<string, unknown>;

export function previewView(path: string): unknown {
  const url = new URL(path.replace(/^\/api(?=\/)/, ""), "http://preview");
  const current = url.searchParams.get("current");
  if (current) url.searchParams.set("current", current.split("?")[0] ?? "/");
  const hit = views[url.pathname + url.search] ?? views[url.pathname];
  return hit === undefined ? undefined : rebase(hit);
}

export function previewResponse(path: string, init?: RequestInit): Response {
  const body = previewView(path);
  if (body !== undefined) return Response.json(body);
  return (init?.method ?? "GET") === "GET"
    ? new Response(`${path} is not in the preview fixtures`, { status: 404 })
    : new Response(null, { status: 204 });
}
