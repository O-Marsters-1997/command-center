export function searchedPath(pathname: string, search: string, q: string): string {
  const params = new URLSearchParams(search);
  params.delete("page");
  if (q) params.set("q", q);
  else params.delete("q");
  const query = params.toString();
  return query ? `${pathname}?${query}` : pathname;
}
