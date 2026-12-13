let views: Promise<Record<string, unknown>> | undefined;

function load(): Promise<Record<string, unknown>> {
  views ??= fetch("/__prototype-views").then(async (res) => {
    if (!res.ok) throw new Error(`prototype views: ${res.status} ${await res.text()}`);
    return (await res.json()) as Record<string, unknown>;
  });
  return views;
}

export async function prototypeResponse(path: string, init?: RequestInit): Promise<Response> {
  const all = await load();
  const url = new URL(path.replace(/^(?!\/api\/)/, "/api"), "http://preview");
  const current = url.searchParams.get("current");
  if (current) url.searchParams.set("current", current.split("?")[0] ?? "/");
  const body = all[url.pathname + url.search] ?? all[url.pathname];
  if (body !== undefined) return Response.json(body);
  return (init?.method ?? "GET") === "GET"
    ? new Response(`${path} is not in the prototype fixture`, { status: 404 })
    : new Response(null, { status: 204 });
}
