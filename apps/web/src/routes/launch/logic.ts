import type { Candidate } from "@cc/wire/view.ts";

export type { Candidate };

export const REFUSED = "refused";

type ToggleResult = { ticked: Set<string> } | { refusal: string };

function names(candidates: Candidate[]): string {
  return candidates.map((c) => `${c.ref} ${c.title}`).join(", ");
}

export function toggleResult(candidates: Candidate[], ticked: Set<string>, url: string): ToggleResult {
  const target = candidates.find((c) => c.url === url);
  const ref = target?.ref ?? url;
  const named = (urls: string[], keep: (u: string) => boolean) =>
    candidates.filter((c) => urls.includes(c.url) && keep(c.url));
  if (!ticked.has(url)) {
    const missing = named(target?.launch_blockers ?? [], (u) => !ticked.has(u));
    if (missing.length > 0) {
      return { refusal: `${ref} is blocked by ${names(missing)} -- tick it first` };
    }
    return { ticked: new Set(ticked).add(url) };
  }
  const dependents = named(target?.dependents ?? [], (u) => ticked.has(u));
  if (dependents.length > 0) {
    return { refusal: `${names(dependents)} depends on ${ref} -- clear it first` };
  }
  const next = new Set(ticked);
  next.delete(url);
  return { ticked: next };
}

export function inSection(candidates: Candidate[], label: string): Candidate[] {
  return candidates.filter((c) => c.label === label);
}

export function inFlight(candidates: Candidate[], sections: { label: string }[]): Candidate[] {
  return candidates.filter((c) => !sections.some((s) => s.label === c.label));
}

export function cancelHref(feature: string): string {
  return feature ? `/f/${encodeURIComponent(feature)}` : "/";
}
