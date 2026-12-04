export function activitySearch(form: FormData): string {
  const params = new URLSearchParams();
  for (const [key, value] of form) {
    if (typeof value === "string" && value !== "") params.set(key, value);
  }
  const query = params.toString();
  return query === "" ? "/activity" : `/activity?${query}`;
}

export function clockTime(stamp: string): string {
  return new Date(stamp).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
}
